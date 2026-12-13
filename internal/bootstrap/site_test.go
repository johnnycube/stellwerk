package bootstrap

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/johnnycube/stellwerk/internal/config"
	"github.com/johnnycube/stellwerk/internal/core/ports"
	"github.com/johnnycube/stellwerk/internal/core/ports/portstest"
)

const heroDir = "../../site/assets/hero/"

type heroEvent struct {
	ID        string          `json:"id"`
	Source    string          `json:"source"`
	Body      json.RawMessage `json:"body"`
	Down      string          `json:"down"`      // this account cannot be reached
	Heartbeat string          `json:"heartbeat"` // nothing is sent, time passes instead
	Silence   string          `json:"silence"`
}

type heroTrace struct {
	Route   string `json:"route"`
	Matched bool   `json:"matched"`
	Action  string `json:"action"`
	Reason  string `json:"reason,omitempty"`
}

type heroDelivery struct {
	Destination string `json:"destination"`
	Endpoint    string `json:"endpoint"`
	Address     string `json:"address"`
	Status      string `json:"status"`
	Sends       int    `json:"sends,omitempty"`
	Loud        bool   `json:"loud"`
	Priority    string `json:"priority"`
	Message     string `json:"message"`
	HTML        string `json:"html"`
}

type heroOutcome struct {
	HTTP       int            `json:"http,omitempty"` // what the sender gets
	Verdict    string         `json:"verdict"`
	Trace      []heroTrace    `json:"trace,omitempty"`
	Deliveries []heroDelivery `json:"deliveries"`
	Digest     string         `json:"digest,omitempty"` // the summary that follows
}

// The website's home page shows what stellwerk does with a few events. This
// runs them through the real decoders, rules, queues and fallbacks, with the
// configuration printed on that page, and compares the result with the file
// the page is built from. UPDATE_SITE=1 writes it.
func TestSiteHeroShowsWhatHappens(t *testing.T) {
	var events []heroEvent
	raw, err := os.ReadFile(heroDir + "events.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &events); err != nil {
		t.Fatal(err)
	}
	got := map[string]heroOutcome{}
	for _, e := range events {
		got[e.ID] = runHeroEvent(t, e)
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(got); err != nil {
		t.Fatal(err)
	}
	if os.Getenv("UPDATE_SITE") != "" {
		if err := os.WriteFile(heroDir+"outcomes.json", buf.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, _ := os.ReadFile(heroDir + "outcomes.json")
	if !bytes.Equal(want, buf.Bytes()) {
		t.Errorf("site/assets/hero/outcomes.json is stale, run UPDATE_SITE=1 go test -tags goolm -run SiteHero ./internal/bootstrap\n%s", buf.String())
	}
}

func runHeroEvent(t *testing.T, e heroEvent) heroOutcome {
	t.Helper()
	raw, err := os.ReadFile(heroDir + "stellwerk.yaml")
	if err != nil {
		t.Fatal(err)
	}
	doc := os.Expand(string(raw), func(string) string { return "secret" }) + "\ndelivery: { max_backoff: 1ms }\n"
	cfg, err := config.Parse([]byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	a, err := Build(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	clock := portstest.NewClock()
	a.Clock = clock
	senders := map[string]ports.Sender{}
	for _, ep := range []string{"matrix/default", "push/default", "mail/default"} {
		s := portstest.NewSender()
		s.FailAll(ep == e.Down)
		senders[ep] = s
	}
	a.Wire(senders)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go a.Deliver.Run(ctx)

	var out heroOutcome
	if e.Heartbeat != "" {
		wait, err := time.ParseDuration(e.Silence)
		if err != nil {
			t.Fatal(err)
		}
		a.Heartbeats.Check() // the watch starts
		clock.Advance(wait)
		a.Heartbeats.Check()
	} else {
		out.HTTP = post(a.HTTP.Handler(), "/in/"+e.Source, "secret", string(e.Body)).Code
	}
	if a.Digests.Waiting() > 0 {
		post(a.HTTP.Handler(), "/in/"+e.Source, "secret", strings.Replace(string(e.Body), "Night Mail (1936)", "Coal Face (1935)", 1))
	}

	var entry struct {
		Verdict    string
		Trace      []heroTrace
		Deliveries []struct {
			heroDelivery
			Attempts []json.RawMessage
		}
	}
	finished := func() bool {
		l := a.Audit.List(ports.AuditQuery{Limit: 10})
		if len(l) == 0 {
			return false
		}
		rec := httptest.NewRecorder()
		a.HTTP.UIHandler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/audit/"+l[len(l)-1].ID, nil))
		if err := json.Unmarshal(rec.Body.Bytes(), &entry); err != nil {
			t.Fatal(err)
		}
		return entry.Verdict != "pending" || a.Digests.Waiting() > 0
	}
	eventually(t, "the audit entry of "+e.ID, finished)
	out.Verdict, out.Trace = entry.Verdict, entry.Trace
	for _, d := range entry.Deliveries {
		d.Sends = len(d.Attempts)
		out.Deliveries = append(out.Deliveries, d.heroDelivery)
	}
	if a.Digests.Waiting() > 0 {
		clock.Advance(12 * time.Hour)
		a.Digests.FlushAll()
		matrix := senders["matrix/default"].(*portstest.Sender)
		eventually(t, "the digest", func() bool { return len(matrix.Sent()) == 1 })
		out.Digest = matrix.Sent()[0].Msg.Markdown
	}
	return out
}
