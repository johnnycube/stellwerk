package bootstrap

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/johnnycube/stellwerk/internal/config"
)

// mark is part of every secret in these tests, so one search finds them all.
const mark = "s3cr3t"

type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string { s.mu.Lock(); defer s.mu.Unlock(); return s.b.String() }

// outcome is everything a failed delivery leaves behind.
type outcome struct {
	code                int
	reply, log, ui, aud string
}

// deliverOnce runs a real target of the given type and settings, posts one
// message and collects what is said about it: to the sender, in the log, in
// the error fields of the UI's audit API and of the audit file.
func deliverOnce(t *testing.T, typ, settings, address string) outcome {
	t.Helper()
	return deliverWith(t, fmt.Sprintf("{ push: { type: %s, settings: %s } }", typ, settings), address)
}

func deliverWith(t *testing.T, targets, address string) outcome {
	t.Helper()
	dir := t.TempDir()
	cfg, err := config.Parse([]byte(fmt.Sprintf(`
sources: { app: { kind: generic, token: t } }
targets: %s
destinations: { phone: { target: push, address: %q } }
routes: [ { to: phone } ]
delivery: { max_retries: 2, max_backoff: 1ms, timeout: 5s }
audit: { file: %s, log: true }
`, targets, address, filepath.Join(dir, "audit.jsonl"))))
	if err != nil {
		t.Fatal(err)
	}
	var log syncBuffer
	a, err := Build(cfg, slog.New(slog.NewTextHandler(&log, &slog.HandlerOptions{Level: slog.LevelDebug})))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := a.Connect(ctx); err != nil {
		t.Fatal(err)
	}
	go a.Deliver.Run(ctx)
	rec := post(a.HTTP.Handler(), "/in/app", "t", `{"message":"hello"}`)
	o := outcome{code: rec.Code, reply: rec.Body.String()}
	var list struct{ Entries []struct{ ID string } }
	if err := json.Unmarshal(uiDo(a.HTTP.UIHandler(), "GET", "/api/audit", "", false).Body.Bytes(), &list); err != nil || len(list.Entries) != 1 {
		t.Fatalf("audit list: %v %+v", err, list)
	}
	for _, path := range []string{"/api/audit/" + list.Entries[0].ID, "/api/flows"} {
		o.ui += errorFields(t, uiDo(a.HTTP.UIHandler(), "GET", path, "", false).Body.Bytes()) + "\n"
	}
	eventually(t, "the audit file", func() bool {
		b, _ := os.ReadFile(filepath.Join(dir, "audit.jsonl"))
		if len(bytes.TrimSpace(b)) == 0 {
			return false
		}
		o.aud = errorFields(t, b)
		return true
	})
	o.log = log.String()
	return o
}

// errorFields joins every "error" and "lastError" value in JSON documents.
func errorFields(t *testing.T, raw []byte) string {
	t.Helper()
	var out []string
	var walk func(any)
	walk = func(v any) {
		switch v := v.(type) {
		case map[string]any:
			for k, x := range v {
				if s, ok := x.(string); ok && strings.Contains(strings.ToLower(k), "error") {
					out = append(out, s)
				}
				walk(x)
			}
		case []any:
			for _, x := range v {
				walk(x)
			}
		}
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	for {
		var v any
		if err := dec.Decode(&v); err == io.EOF {
			break
		} else if err != nil {
			t.Fatalf("%v in %s", err, raw)
		}
		walk(v)
	}
	return strings.Join(out, "\n")
}

func (o outcome) mustNotContain(t *testing.T, secrets ...string) {
	t.Helper()
	for where, text := range map[string]string{"answer to the sender": o.reply, "log": o.log, "web UI": o.ui, "audit file": o.aud} {
		for _, s := range secrets {
			if strings.Contains(text, s) {
				t.Errorf("%s contains %q:\n%s", where, s, text)
			}
		}
	}
}

// echo answers with everything it was sent, the way some servers and proxies
// explain an error.
func echo(code int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		w.WriteHeader(code)
		fmt.Fprintf(w, "cannot %s %s (%s, %s) ", r.Method, r.URL, html.EscapeString(r.URL.String()), url.QueryEscape(r.URL.String()))
		for _, h := range []string{"Authorization", "X-Auth", "Cookie"} {
			fmt.Fprintf(w, "%s: %s ", h, r.Header.Get(h))
		}
		w.Write(b)
	}
}

func TestFailedDeliveryKeepsSecretsToItself(t *testing.T) {
	down := httptest.NewServer(nil)
	downURL := down.URL
	down.Close()
	b64 := base64.StdEncoding.EncodeToString([]byte("bot:" + mark + "-password"))
	for name, h := range map[string]http.Handler{"refused": nil, "echo 500": echo(500), "echo 404": echo(404)} {
		base := downURL
		if h != nil {
			srv := httptest.NewServer(h)
			t.Cleanup(srv.Close)
			base = srv.URL
		}
		host := strings.TrimPrefix(base, "http://")
		for typ, c := range map[string]struct{ settings, address string }{
			"webhook": {fmt.Sprintf(`{ url: "http://bot:%s-userinfo@%s/hook/%s-path?key=%s-query&b=1", headers: { X-Auth: %s-header, Cookie: "sid=%s-cookie", Authorization: "Bearer %s-bearer" } }`, mark, host, mark, mark, mark, mark, mark), "&to=" + mark + "-address"},
			"ntfy":    {fmt.Sprintf(`{ url: "%s/%s-path", token: tk_%s }`, base, mark, mark), mark + "-topic"},
		} {
			t.Run(typ+" "+name, func(t *testing.T) {
				o := deliverOnce(t, typ, c.settings, c.address)
				o.mustNotContain(t, mark)
				if o.code != http.StatusBadGateway || !strings.Contains(o.reply, "push") || strings.Contains(o.reply, host) || strings.Contains(o.reply, "cannot POST") {
					t.Errorf("the sender gets a 502 that names the target and nothing it said: %d %s", o.code, o.reply)
				}
				for where, text := range map[string]string{"log": o.log, "web UI": o.ui, "audit file": o.aud} {
					want := "connection refused"
					if h != nil {
						want = strings.TrimPrefix(name, "echo ")
					}
					if !strings.Contains(text, want) {
						t.Errorf("the %s must still say what went wrong (%s):\n%s", where, want, text)
					}
				}
			})
		}
		t.Run("ntfy basic auth "+name, func(t *testing.T) {
			o := deliverOnce(t, "ntfy", fmt.Sprintf(`{ url: "%s", username: bot, password: %s-password }`, base, mark), "alerts-topic")
			o.mustNotContain(t, mark, b64, "alerts-topic")
		})
	}
}

// The settings of a target can come from an anchor in another target.
func TestSecretsBehindAnchorsStayInside(t *testing.T) {
	srv := httptest.NewServer(echo(500))
	defer srv.Close()
	o := deliverWith(t, fmt.Sprintf(`{ a: { type: webhook, settings: &shared { url: %q, headers: { X-Auth: &k %s-merged } } },
  push: { type: webhook, settings: { <<: *shared, headers: { Cookie: *k } } } }`, srv.URL, mark), "/x")
	o.mustNotContain(t, mark)
	if !strings.Contains(o.log, "500") {
		t.Errorf("log:\n%s", o.log)
	}
}

// Words of the configuration can be words of the message, too.
func TestTheErrorStaysReadable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { http.Error(w, "no webhook here", 500) }))
	defer srv.Close()
	o := deliverOnce(t, "webhook", fmt.Sprintf("{ url: %q }", srv.URL+"/webhook?b=answered"), "&c=500")
	if !strings.Contains(o.log, "webhook answered 500 Internal Server Error: no <redacted> here") {
		t.Errorf("log:\n%s", o.log)
	}
}

// 307 and 308 keep method and body, so nothing is lost on the same host. The
// credentials in the URL go along.
func TestRedirectOnTheSameHostIsFollowed(t *testing.T) {
	for _, code := range []int{307, 308} {
		for _, typ := range []string{"webhook", "ntfy"} {
			t.Run(fmt.Sprint(typ, " ", code), func(t *testing.T) {
				var mu sync.Mutex
				got := ""
				final := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
					b, _ := io.ReadAll(r.Body)
					mu.Lock()
					got = r.Method + " " + r.Header.Get("Authorization") + " " + string(b)
					mu.Unlock()
				}))
				defer final.Close()
				srv := httptest.NewServer(http.RedirectHandler(final.URL+"/new", code))
				defer srv.Close()
				o := deliverOnce(t, typ, fmt.Sprintf("{ url: %q }", strings.Replace(srv.URL, "http://", "http://bot:pw@", 1)), "/topic")
				mu.Lock()
				defer mu.Unlock()
				if o.code != http.StatusOK || !strings.HasPrefix(got, "POST Basic Ym90OnB3 ") || !strings.Contains(got, "hello") {
					t.Errorf("answer %d %s, arrived: %s\n%s", o.code, o.reply, got, o.log)
				}
			})
		}
	}
}

// A mail server may repeat what it did not like, credentials included.
func TestFailedMailKeepsThePasswordToItself(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				_ = c.SetDeadline(time.Now().Add(5 * time.Second))
				fmt.Fprint(c, "220 mail ESMTP\r\n")
				sc := bufio.NewScanner(c)
				for sc.Scan() {
					if strings.HasPrefix(sc.Text(), "EHLO") {
						fmt.Fprint(c, "250-mail\r\n250 AUTH PLAIN\r\n")
						continue
					}
					fmt.Fprintf(c, "535 not accepted: %s (bot, %s-password)\r\n", sc.Text(), mark)
				}
			}()
		}
	}()
	o := deliverOnce(t, "email", fmt.Sprintf(`{ host: 127.0.0.1, port: %d, tls: none, username: bot, password: %s-password, from: a@example.org }`, l.Addr().(*net.TCPAddr).Port, mark), "me@example.org")
	o.mustNotContain(t, mark, base64.StdEncoding.EncodeToString([]byte("\x00bot\x00"+mark+"-password")))
	if strings.Contains(o.reply, "535") || !strings.Contains(o.reply, "push") {
		t.Errorf("reply: %s", o.reply)
	}
	if !strings.Contains(o.log, "535") {
		t.Errorf("the log must keep the reason:\n%s", o.log)
	}
}

// A followed redirect turns the POST into a GET without a body: the message
// is lost and looks delivered. With 307 and 308 the message and its
// credentials go wherever the answer says, so that counts for another host.
func TestRedirectIsAFailedDelivery(t *testing.T) {
	var mu sync.Mutex
	hits := 0
	final := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { mu.Lock(); hits++; mu.Unlock() }))
	defer final.Close()
	other := strings.Replace(final.URL, "127.0.0.1", "localhost", 1)
	for _, code := range []int{301, 302, 303, 307, 308} {
		to := final.URL
		if code >= 307 {
			to = other
		}
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, to+"/"+mark+"-location", code)
		}))
		for _, typ := range []string{"webhook", "ntfy"} {
			t.Run(fmt.Sprint(typ, " ", code), func(t *testing.T) {
				o := deliverOnce(t, typ, fmt.Sprintf("{ url: %q }", srv.URL+"/hook"), "/topic")
				if o.code != http.StatusBadGateway {
					t.Errorf("answer %d %s", o.code, o.reply)
				}
				if !strings.Contains(o.log, "redirect") || !strings.Contains(o.ui, to) {
					t.Errorf("log and UI must say where the redirect goes:\n%s\n%s", o.ui, o.log)
				}
				o.mustNotContain(t, mark)
			})
		}
		srv.Close()
	}
	mu.Lock()
	defer mu.Unlock()
	if hits != 0 {
		t.Errorf("the redirect was followed %d times", hits)
	}
}
