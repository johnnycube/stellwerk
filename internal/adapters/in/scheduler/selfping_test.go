package scheduler

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestSelfPing(t *testing.T) {
	var mu sync.Mutex
	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		got = append(got, r.URL.Path+"|"+string(b))
		mu.Unlock()
		if r.URL.Path == "/broken" {
			w.WriteHeader(500)
		}
	}))
	defer srv.Close()
	healthy := true
	var hmu sync.Mutex
	p := &SelfPing{
		URL: srv.URL + "/uuid", Every: 20 * time.Millisecond, Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Health: func() (bool, string) { hmu.Lock(); defer hmu.Unlock(); return healthy, "matrix/alerts not ready" },
	}
	ctx, cancel := context.WithCancel(context.Background())
	go p.Run(ctx)
	time.Sleep(30 * time.Millisecond)
	hmu.Lock()
	healthy = false
	hmu.Unlock()
	time.Sleep(50 * time.Millisecond)
	cancel()
	mu.Lock()
	seen := append([]string(nil), got...)
	mu.Unlock()
	if len(seen) < 3 || seen[0] != "/uuid|" || seen[len(seen)-1] != "/uuid/fail|matrix/alerts not ready" {
		t.Errorf("%v", seen)
	}
	// custom fail URL, broken server and bad URLs are logged, not fatal
	p2 := &SelfPing{URL: srv.URL + "/broken", FailURL: srv.URL + "/f", Health: func() (bool, string) { return true, "" }, Log: p.Log}
	p2.Client = srv.Client()
	p2.ping(context.Background())
	p3 := &SelfPing{URL: "http://127.0.0.1:1", Health: func() (bool, string) { return true, "" }, Log: p.Log, Client: srv.Client()}
	p3.ping(context.Background())
	p4 := &SelfPing{URL: "://bad", Health: func() (bool, string) { return true, "" }, Log: p.Log, Client: srv.Client()}
	p4.ping(context.Background())
}

// The address of the outside service is its password.
func TestSelfPingLogsNoAddress(t *testing.T) {
	var log bytes.Buffer
	say := func(url string) string {
		log.Reset()
		p := &SelfPing{URL: url, Every: time.Hour, Health: func() (bool, string) { return true, "" }, Log: slog.New(slog.NewTextHandler(&log, nil))}
		ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
		defer cancel()
		p.Run(ctx)
		return log.String()
	}
	for url, want := range map[string]string{
		"http://127.0.0.1:1/s3cr3t?key=s3cr3t":     "connection refused",
		"http://user:s3cr3t/x@127.0.0.1:1/s3cr3t":  "bad url",
		"nonsense://127.0.0.1:1/s3cr3t?key=s3cr3t": "unsupported protocol scheme",
	} {
		if got := say(url); strings.Contains(got, "s3cr3t") || !strings.Contains(got, want) {
			t.Errorf("want %q and no secret:\n%s", want, got)
		}
	}
}

// The outside service may move its address. A ping has no content that could
// get lost, but the address it left is nobody else's business.
func TestSelfPingFollowsRedirects(t *testing.T) {
	var log bytes.Buffer
	pings := make(chan string, 9)
	final := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { pings <- r.URL.Path + " " + r.Referer() }))
	defer final.Close()
	srv := httptest.NewServer(http.RedirectHandler(strings.Replace(final.URL, "127.0.0.1", "localhost", 1)+"/moved", http.StatusMovedPermanently))
	defer srv.Close()
	p := &SelfPing{URL: srv.URL + "/s3cr3t", Every: time.Hour, Health: func() (bool, string) { return true, "" }, Log: slog.New(slog.NewTextHandler(&log, nil))}
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	p.Run(ctx)
	select {
	case got := <-pings:
		if got != "/moved " || log.Len() > 0 {
			t.Errorf("ping and referer: %q, log: %s", got, log.String())
		}
	default:
		t.Errorf("no ping, log: %s", log.String())
	}
}
