package matrix

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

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
