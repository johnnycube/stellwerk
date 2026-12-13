package bootstrap

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"

	"github.com/johnnycube/stellwerk/internal/adapters/in/source"
	"github.com/johnnycube/stellwerk/internal/adapters/out/target"
	"github.com/johnnycube/stellwerk/internal/adapters/out/target/email"
	"github.com/johnnycube/stellwerk/internal/adapters/out/target/matrix"
	"github.com/johnnycube/stellwerk/internal/adapters/out/target/ntfy"
	"github.com/johnnycube/stellwerk/internal/adapters/out/target/webhook"
	"github.com/johnnycube/stellwerk/internal/config"
)

// docsBase is the rest of the configuration around a snippet of the website.
// A snippet wins: its entries replace those with the same name, and a list
// replaces the whole list.
const docsBase = `
node_id: a
sources:
  x: { kind: generic, token: t }
  alertmanager: { kind: alertmanager, token: t }
targets:
  matrix:
    type: matrix
    settings: { homeserver: x, pickle_key: k }
    accounts: { alerts: { user_id: "@a:x" }, media: { user_id: "@b:x" } }
  other: { type: ntfy }
destinations:
  critical: { target: other, address: a }
  warning: { target: other, address: b }
  misc: { target: other, address: c }
  media: { target: other, address: d }
  alerts: { target: other, address: e }
  pager: { target: other, address: f }
  phone: { target: other, address: g }
  inbox: { target: other, address: h }
routes: [ { to: misc } ]
`

// Every snippet on the website that starts with "# stellwerk.yaml" must be a
// valid config without unknown keys, with rules and expressions that compile,
// and the tests: in it must pass.
func TestDocsSnippets(t *testing.T) {
	const root = "../../site/content/docs"
	block := regexp.MustCompile("(?s)```yaml\n(# stellwerk\\.yaml.*?\n)```")
	checked, tested := 0, 0
	err := filepath.WalkDir(root, func(path string, _ fs.DirEntry, err error) error {
		if err != nil || filepath.Ext(path) != ".md" {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, m := range block.FindAllStringSubmatch(string(raw), -1) {
			n, err := checkSnippet(m[1])
			if err != nil {
				t.Errorf("%s:\n%s\n%v", path, m[1], err)
			}
			checked++
			tested += n
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if checked < 35 || tested < 20 {
		t.Errorf("only %d snippets and %d tests found in %s", checked, tested, root)
	}
}

// A misspelled setting or option has to fail, since the program ignores it.
func TestDocsSnippetsAreStrict(t *testing.T) {
	for _, doc := range []string{
		"targets: { matrix: { type: matrix, settings: { homserver: x } } }",
		"targets: { matrix: { type: matrix, accounts: { alerts: { user: x } } } }",
		"targets: { other: { type: ntfy, settings: { address: x } } }",
		"sources: { y: { kind: generic, token: t, options: { label: { a: b } } } }",
		"sources: { y: { kind: ntfy, token: t, options: { a: b } } }",
		"route: []",
	} {
		if _, err := checkSnippet(doc); err == nil {
			t.Errorf("accepted: %s", doc)
		}
	}
}

// checkSnippet runs one snippet and returns the number of its rule tests.
func checkSnippet(doc string) (int, error) {
	full, err := withDocsBase(os.Expand(doc, func(string) string { return "secret" }))
	if err != nil {
		return 0, err
	}
	cfg, err := config.Parse(full)
	if err != nil {
		return 0, err
	}
	if err := checkSettings(cfg); err != nil {
		return 0, err
	}
	if haFactory == nil {
		cfg.HA.Enabled = false // built with -tags noha, which refuses it
	}
	a, err := Build(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		return 0, err
	}
	var out strings.Builder
	if a.RunTests(&out) > 0 {
		return 0, fmt.Errorf("%s", out.String())
	}
	return len(cfg.Tests), nil
}

func withDocsBase(doc string) ([]byte, error) {
	full, snippet := map[string]any{}, map[string]any{}
	if err := yaml.Unmarshal([]byte(docsBase), &full); err != nil {
		return nil, err
	}
	if err := yaml.Unmarshal([]byte(doc), &snippet); err != nil {
		return nil, err
	}
	for key, v := range snippet {
		base, ok1 := full[key].(map[string]any)
		own, ok2 := v.(map[string]any)
		if !ok1 || !ok2 {
			full[key] = v
			continue
		}
		for name, entry := range own {
			base[name] = entry
		}
	}
	return yaml.Marshal(full)
}

// checkSettings decodes settings and options again, with unknown keys as errors.
func checkSettings(cfg *config.Config) error {
	for name, tc := range cfg.Targets {
		for _, acc := range tc.AccountNames() {
			own := tc.Accounts[acc]
			merged, err := target.MergeSettings(&tc.Settings, &own)
			if err != nil {
				return err
			}
			into, ok := map[string]any{"matrix": &matrix.Settings{}, "email": &email.Settings{}, "ntfy": &ntfy.Settings{}, "webhook": &webhook.Settings{}}[tc.Type]
			if !ok {
				return fmt.Errorf("targets.%s: no settings known for type %q", name, tc.Type)
			}
			if err := decodeStrict(merged, into); err != nil {
				return fmt.Errorf("targets.%s, account %s: %w", name, acc, err)
			}
		}
	}
	for name, s := range cfg.Sources {
		into, ok := map[string]any{"generic": &source.GenericOptions{}, "alertmanager": &source.AlertmanagerOptions{}, "cloudevents": &source.CloudEventsOptions{}}[s.Kind]
		if !ok {
			into = &struct{}{} // the other kinds have no options
		}
		opts := s.Options
		if err := decodeStrict(&opts, into); err != nil {
			return fmt.Errorf("sources.%s.options: %w", name, err)
		}
	}
	return nil
}

func decodeStrict(n *yaml.Node, into any) error {
	if n.Kind == 0 {
		return nil
	}
	raw, err := yaml.Marshal(n)
	if err != nil {
		return err
	}
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	return dec.Decode(into)
}
