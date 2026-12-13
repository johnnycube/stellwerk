package redact

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"go.yaml.in/yaml/v4"
)

func TestError(t *testing.T) {
	if Error(nil, "secret") != nil {
		t.Error("nil stays nil")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, "http://bot:hunter22@hooks.example.org/T0/abcdef?key=xyz1", nil)
	_, sent := http.DefaultClient.Do(req)
	badURL := "https://hooks.example.org:topic99/x"
	_, parse := url.Parse(badURL) //nolint:staticcheck // the point of the test
	for name, c := range map[string]struct {
		err  error
		want string
	}{
		"request": {sent, "post request: context canceled"},
		"wrapped": {fmt.Errorf("webhook: %w", sent), "webhook: post request: context canceled"},
		"joined":  {errors.Join(errors.New("one"), sent), "one\npost request: context canceled"},
		"parse":   {fmt.Errorf("webhook: %w", parse), "webhook: not a valid URL"},
		"plain":   {errors.New("answer: token abcd-1234 refused"), "answer: token <redacted> refused"},
	} {
		got := Error(c.err, "abcd-1234")
		if got.Error() != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
		if !errors.Is(got, c.err) {
			t.Errorf("%s: the cause must stay reachable", name)
		}
	}
	if !errors.Is(Error(fmt.Errorf("x: %w", sent)), context.Canceled) {
		t.Error("context.Canceled must stay reachable")
	}
}

func TestText(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"webhook answered 404: no hook here", "webhook answered 404: no <redacted> here"},
		{"key=p%26ss+w%C3%B6rd1 p&amp;ss wörd1", "key=<redacted> <redacted>"},
		{"you sent cCZzcyB3w7ZyZDE=", "you sent <redacted>"},
		{"abc is short", "abc is short"},
		{"k=P%26SS+W%c3%b6RD1", "k=<redacted>"},
		{"HOOK unhook hooks", "<redacted> unhook hooks"},
		{"you sent p&ss w…", "you sent <redacted>…"},
	} {
		if got := Text(c.in, "hook", "p&ss wörd1", "abc", ""); got != c.want {
			t.Errorf("%q: %q, want %q", c.in, got, c.want)
		}
	}
}

func TestSettings(t *testing.T) {
	var n yaml.Node
	if err := yaml.Unmarshal([]byte(`
url: https://bot:pw-user@hooks.example.org/api/v2key/last?sign=sig-query
token: tk_one
headers: { X-Auth: header-one, Cookie: "sid=cookie-one; b=cookie-two", Authorization: Bearer bearer-one }
list: [ { password: nested-pw } ]
username: me
password: main-pw
title_header: X-Title
`), &n); err != nil {
		t.Fatal(err)
	}
	all := "\n" + strings.Join(Settings(&n), "\n") + "\n"
	for _, want := range []string{"pw-user", "v2key", "last", "sig-query", "tk_one", "header-one", "cookie-one", "cookie-two", "bearer-one", "nested-pw", "main-pw", "me:main-pw"} {
		if !strings.Contains(all, "\n"+want+"\n") {
			t.Errorf("%s is missing in %q", want, all)
		}
	}
	for _, not := range []string{"X-Title", "hooks.example.org", "api", "me"} {
		if strings.Contains(all, "\n"+not+"\n") {
			t.Errorf("%s is no secret", not)
		}
	}
	if Settings(nil) != nil {
		t.Error("no settings, no secrets")
	}
}

// YAML anchors, aliases and merge keys are another way to write a setting.
func TestSettingsWithAnchors(t *testing.T) {
	var doc struct{ Shared, Settings yaml.Node }
	if err := yaml.Unmarshal([]byte(`
shared: &shared { token: merged-token, headers: &h { X-Auth: merged-header } }
settings:
  <<: [*shared, { password: &pw merged-password }]
  username: somebody
  secret_key: *pw
  accounts: [ { headers: *h, url: &u "https://hooks.example.org/alias-path" } ]
  url: *u
`), &doc); err != nil {
		t.Fatal(err)
	}
	all := "\n" + strings.Join(Settings(&doc.Settings), "\n") + "\n"
	for _, want := range []string{"merged-token", "merged-header", "merged-password", "somebody:merged-password", "alias-path"} {
		if !strings.Contains(all, "\n"+want+"\n") {
			t.Errorf("%s is missing in %q", want, all)
		}
	}
	loop := &yaml.Node{Kind: yaml.MappingNode}
	loop.Content = []*yaml.Node{{Kind: yaml.ScalarNode, Value: "a"}, {Kind: yaml.AliasNode, Alias: loop}}
	Settings(loop) // must return
}

// What a header says about the format is no secret, and part of many answers.
func TestHarmlessHeadersStayReadable(t *testing.T) {
	var n yaml.Node
	if err := yaml.Unmarshal([]byte(`headers: { accept: application/json, Content-Type: "text/plain; charset=utf-8", User-Agent: stellwerk-hook, X-Type: plain-secret }`), &n); err != nil {
		t.Fatal(err)
	}
	const answer = "want application/json, got text/plain from stellwerk-hook"
	if got := Text(answer, Settings(&n)...); got != answer {
		t.Errorf("%q", got)
	}
	if got := Text("plain-secret", Settings(&n)...); got != Mark {
		t.Errorf("every other header is a secret: %q", got)
	}
}

// The text comes from another system, which may answer whatever it likes.
func TestLongTexts(t *testing.T) {
	start := time.Now()
	Text(strings.Repeat("key1 xkey1 ", 400_000), "key1")
	if d := time.Since(start); d > 2*time.Second {
		t.Errorf("4 MB took %s", d)
	}
	got := Error(errors.New(strings.Repeat("ä", 1<<20)+"long-secret"), "long-secret").Error()
	if len(got) > 8<<10 || !strings.HasSuffix(got, Cut) || !utf8.ValidString(got) {
		t.Errorf("%d bytes, ends with %q", len(got), got[max(0, len(got)-10):])
	}
	if got := Error(errors.New(strings.Repeat("a", 4<<10-6)+" long-secret"), "long-secret").Error(); strings.Contains(got, "long") {
		t.Errorf("the cut went through a secret and left its beginning: %q", got[len(got)-20:])
	}
}

func TestURL(t *testing.T) {
	for in, want := range map[string]string{
		"https://ntfy.example.org":              "https://ntfy.example.org",
		"https://ntfy.example.org/":             "https://ntfy.example.org/",
		"https://hooks.example.org/T0/x":        "https://hooks.example.org/<redacted>",
		"https://hooks.example.org?key=x":       "https://hooks.example.org/<redacted>",
		"https://bot:pw@hooks.example.org:8443": "https://hooks.example.org:8443/<redacted>",
		"https://bad:port/x":                    "<redacted>",
	} {
		if got := URL(in); got != want {
			t.Errorf("%s: %s, want %s", in, got, want)
		}
	}
}
