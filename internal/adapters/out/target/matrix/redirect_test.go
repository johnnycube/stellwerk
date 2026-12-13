package matrix

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

// The login carries the password. It goes to the configured homeserver only.
func TestLoginFollowsNoRedirectToAnotherHost(t *testing.T) {
	var followed atomic.Bool
	final := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		followed.Store(true)
		http.Error(w, "{}", http.StatusForbidden)
	}))
	defer final.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, strings.Replace(final.URL, "127.0.0.1", "localhost", 1)+r.URL.Path, http.StatusPermanentRedirect)
	}))
	defer srv.Close()
	_, err := New(context.Background(), Settings{Homeserver: srv.URL, UserID: "@a:example.org", Password: "pw", PickleKey: "k", Database: filepath.Join(t.TempDir(), "m.db")},
		slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	if err == nil || followed.Load() || !strings.Contains(err.Error(), "redirect") {
		t.Errorf("followed: %v, err: %v", followed.Load(), err)
	}
}

// A homeserver behind a proxy that asks for https, for example.
func TestLoginFollowsTheSameHost(t *testing.T) {
	for code, want := range map[int]bool{301: false, 302: false, 307: true, 308: true} {
		var body atomic.Value
		final := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPost {
				b, _ := io.ReadAll(r.Body)
				body.Store(string(b))
			}
			http.Error(w, `{"errcode":"M_FORBIDDEN","error":"wrong password"}`, http.StatusForbidden)
		}))
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, final.URL+r.URL.Path, code)
		}))
		_, err := New(context.Background(), Settings{Homeserver: srv.URL, UserID: "@a:example.org", Password: "pw-of-a", PickleKey: "k", Database: filepath.Join(t.TempDir(), "m.db")},
			slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
		srv.Close()
		final.Close()
		got, _ := body.Load().(string)
		if arrived := strings.Contains(got, "pw-of-a"); arrived != want || err == nil || strings.Contains(err.Error(), "redirect") == want {
			t.Errorf("%d: login arrived: %v, want %v, err: %v", code, arrived, want, err)
		}
	}
}

// mautrix logs by itself, with the address of every request.
func TestLibraryLogsNoSecrets(t *testing.T) {
	var out bytes.Buffer
	log := libraryLog(&out, Settings{Homeserver: "https://bot:s3cr3t-pw@hs.example.org/s3cr3t-path", Password: "s3cr3t-matrix", PickleKey: "4711"})
	log.Warn().Err(errors.New(`Get "https://bot:s3cr3t-pw@hs.example.org/s3cr3t-path/x": EOF`)).
		Str("url", "https://bot:s3cr3t-pw@hs.example.org/_matrix/client/v3/sync?since=s1").Int("retry_in_seconds", 4711).
		RawJSON("req_body", []byte(`{"password":"s3cr3t-matrix"}`)).Msg("Request failed, retrying")
	got := out.String()
	for _, not := range []string{"s3cr3t", "since=", "/sync"} {
		if strings.Contains(got, not) {
			t.Errorf("%q is in %s", not, got)
		}
	}
	for _, want := range []string{"WRN", "Request failed, retrying", "hs.example.org", "EOF", "4711"} {
		if !strings.Contains(got, want) {
			t.Errorf("%q is missing in %s", want, got)
		}
	}
	out.Reset()
	if log.Info().Msg("chatter"); out.Len() > 0 {
		t.Error("only warnings and errors")
	}
}
