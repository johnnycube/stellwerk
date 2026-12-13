//go:build chart

// Package chart tests the Helm chart the way people get it: packaged by the
// target the release workflow uses, rendered by helm, and its configuration
// started with the real binary. It needs helm, no cluster.
//
//	go test -tags "goolm chart" -v ./test/chart
package chart

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/base64"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"go.yaml.in/yaml/v4"
)

const (
	repo    = "ghcr.io/johnnycube/stellwerk"
	digest  = "sha256:aac0f80ddf4e9413de82690464405550684a14934a417237dc9756c5c7316d79"
	release = "v1.2.3" // the Git tag
	pushed  = "1.2.3"  // what {{version}} of metadata-action makes of it
)

//go:embed values.yaml
var ownConfig string // has no Matrix in it, and sets nothing to null

// chart packages the chart as a release does and returns the archive.
func chart(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	cmd := exec.Command("make", "--no-print-directory", "-C", "../..", "chart", "V="+release, "CHART_DIR="+dir)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("make chart: %v\n%s", err, out)
	}
	return filepath.Join(dir, "stellwerk-"+pushed+".tgz")
}

type object struct {
	Kind     string
	Metadata struct{ Name string }
	Data     map[string]string
	Spec     struct {
		Type     string
		Ports    []port
		Template struct {
			Spec struct {
				Containers []struct {
					Image string
					Ports []port
				}
				Volumes []struct {
					Secret struct {
						SecretName string `yaml:"secretName"`
					}
				}
			}
		}
	}
}

type port struct {
	Name       string
	Port       int
	TargetPort any `yaml:"targetPort"`
}

func has(ports []port, name string) bool {
	for _, p := range ports {
		if p.Name == name {
			return true
		}
	}
	return false
}

// render returns the objects of the chart by kind and name, or helm's error.
func render(t *testing.T, tgz, values string) (map[string]object, string) {
	t.Helper()
	file := filepath.Join(t.TempDir(), "values.yaml")
	if err := os.WriteFile(file, []byte(values), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errs bytes.Buffer
	cmd := exec.Command("helm", "template", "stellwerk", tgz, "-f", file)
	cmd.Stdout, cmd.Stderr = &out, &errs
	if err := cmd.Run(); err != nil {
		return nil, errs.String()
	}
	objects := map[string]object{}
	dec := yaml.NewDecoder(&out)
	for {
		var o object
		if err := dec.Decode(&o); errors.Is(err, io.EOF) {
			return objects, ""
		} else if err != nil {
			t.Fatal(err)
		}
		objects[o.Kind+"/"+o.Metadata.Name] = o
	}
}

func mustRender(t *testing.T, tgz, values string) map[string]object {
	t.Helper()
	objects, errs := render(t, tgz, values)
	if errs != "" {
		t.Fatalf("helm template: %s", errs)
	}
	return objects
}

func TestImageReference(t *testing.T) {
	tgz := chart(t)
	for name, c := range map[string]struct{ values, want string }{
		"default":                {"", repo + ":" + pushed},
		"own tag":                {"image: { tag: 0.1.2 }", repo + ":0.1.2"},
		"own digest":             {"image: { digest: '" + digest + "' }", repo + "@" + digest},
		"tag and digest":         {"image: { tag: 0.1.3, digest: '" + digest + "' }", repo + ":0.1.3@" + digest},
		"tag with a digest":      {"image: { tag: '0.1.3@" + digest + "' }", repo + ":0.1.3@" + digest},
		"a tag that is a number": {"image: { tag: 0.1 }", repo + ":0.1"},
	} {
		t.Run(name, func(t *testing.T) {
			got := mustRender(t, tgz, ownConfig+c.values)["StatefulSet/stellwerk"].Spec.Template.Spec.Containers[0].Image
			if got != c.want {
				t.Errorf("image %s, want %s", got, c.want)
			}
		})
	}
	for values, want := range map[string]string{
		"image: { digest: aac0f80d }":                                      "image.digest",
		"image: { tag: '@" + digest + "' }":                                "image.digest",
		"image: { tag: '0.1.3@" + digest + "', digest: '" + digest + "' }": "image.digest",
	} {
		if _, errs := render(t, tgz, ownConfig+values); !strings.Contains(errs, want) {
			t.Errorf("%s must be refused with a hint: %q", values, errs)
		}
	}
}

// The chart names an image tag, the workflow pushes one. Both come from the
// Git tag, and both have to make the same of it.
func TestReleaseWorkflowPushesTheTagOfTheChart(t *testing.T) {
	raw, err := os.ReadFile("../../.github/workflows/release.yml")
	if err != nil {
		t.Fatal(err)
	}
	wf := string(raw)
	if !strings.Contains(wf, "type=semver,pattern={{version}}\n") {
		t.Error("the image is no longer tagged with the version without a v, change the chart and this test too")
	}
	if !strings.Contains(wf, `make chart V="$GITHUB_REF_NAME"`) || strings.Contains(wf, "helm package") {
		t.Error("the workflow must package the chart with `make chart`, which is what these tests render")
	}
}

// process is a running stellwerk with the configuration the chart rendered.
type process struct {
	url, ui string
	log     *bytes.Buffer
}

func freePort(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().String()
}

// start runs the binary as the pod does. Only addresses and paths differ.
func start(t *testing.T, objects map[string]object, env ...string) process {
	t.Helper()
	dir := t.TempDir()
	write := func(sub string, files map[string]string) string {
		d := filepath.Join(dir, sub)
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
		for name, content := range files {
			if err := os.WriteFile(filepath.Join(d, name), []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		return d
	}
	conf := write("config", map[string]string{
		"stellwerk.yaml": strings.ReplaceAll(objects["ConfigMap/stellwerk"].Data["stellwerk.yaml"], "/data/", dir+"/"),
	})
	secrets := write("secrets", decoded(t, secretOf(objects).Data))
	bin := filepath.Join(dir, "stellwerk")
	if out, err := exec.Command("go", "build", "-tags", "goolm", "-o", bin, "../../cmd/stellwerk").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	p := process{url: "http://" + freePort(t), ui: "http://" + freePort(t), log: &bytes.Buffer{}}
	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, bin)
	cmd.Env = append([]string{
		"STELLWERK_CONFIG=" + filepath.Join(conf, "stellwerk.yaml"), "STELLWERK_CONFIG_DIR=" + secrets,
		"STELLWERK_LISTEN=" + strings.TrimPrefix(p.url, "http://"), "STELLWERK_UI__LISTEN=" + strings.TrimPrefix(p.ui, "http://"),
		"STELLWERK_METRICS__LISTEN=" + freePort(t),
	}, env...)
	cmd.Stdout, cmd.Stderr = p.log, p.log
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { _ = cmd.Wait(); close(done) }()
	t.Cleanup(func() { cancel(); <-done })
	for deadline := time.Now().Add(15 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		if resp, err := http.Get(p.url + "/readyz"); err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return p
			}
		}
		select {
		case <-done:
			t.Fatalf("stellwerk stopped with the configuration of the chart:\n%s", p.log)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatal("stellwerk does not get ready with the configuration of the chart")
		}
	}
}

func secretOf(objects map[string]object) object {
	for key, o := range objects {
		if strings.HasPrefix(key, "Secret/") {
			return o
		}
	}
	return object{}
}

// decoded also makes sure that the chart uses data: a key that has left
// stringData stays in the Secret after an upgrade, and the token of a source
// that is gone keeps stellwerk from starting.
func decoded(t *testing.T, data map[string]string) map[string]string {
	t.Helper()
	if len(data) == 0 {
		t.Fatal("the Secret has no data")
	}
	out := map[string]string{}
	for k, v := range data {
		b, err := base64.StdEncoding.DecodeString(v)
		if err != nil {
			t.Fatal(err)
		}
		out[k] = string(b)
	}
	return out
}

// Without a configuration there is nothing to run, and the pod would only
// restart. helm says so instead.
func TestEmptyConfigIsRefused(t *testing.T) {
	tgz := chart(t)
	for _, values := range []string{"", "existingSecret: mine", "config: { routes: null, ui: null }", "config: null"} {
		if _, errs := render(t, tgz, values); !strings.Contains(errs, "config is empty") {
			t.Errorf("%q: want a hint: %q", values, errs)
		}
	}
}

// An empty token is no token, and "<nil>" is one that everybody can read here.
func TestEmptySecretsAreRefused(t *testing.T) {
	tgz := chart(t)
	for _, value := range []string{"", "null", `""`, `"  "`, "12345678", "true", "[a]"} {
		values := strings.Replace(ownConfig, "app-token", value, 1)
		if _, errs := render(t, tgz, values); !strings.Contains(errs, `secrets."sources.app.token"`) {
			t.Errorf("%q must be refused by name: %q", value, errs)
		}
	}
	// The usual ways to get there: a nested map, and --set with a number.
	nested := strings.Replace(ownConfig, "sources.app.token: app-token", "sources: { app: { token: x } }", 1)
	if _, errs := render(t, tgz, nested); !strings.Contains(errs, "one key per path") || !strings.Contains(errs, "--set-string") {
		t.Errorf("the message must say how to write it: %q", errs)
	}
	for _, value := range []string{"null", `""`, "12345678"} {
		values := ownConfig + "ha: { replicas: 2, secret: " + value + " }"
		if _, errs := render(t, tgz, values); !strings.Contains(errs, "ha.secret") {
			t.Errorf("ha.secret %q must be refused by name: %q", value, errs)
		}
	}
}

// Charts up to 0.1.3 wrote their Secret through stringData. The API server
// keeps the keys of those forever, also the ones that are gone from the
// values. Under its old name the Secret brings them back.
func TestSecretDoesNotReuseTheNameOfOlderCharts(t *testing.T) {
	objects := mustRender(t, chart(t), ownConfig)
	if _, ok := objects["Secret/stellwerk"]; ok {
		t.Error("the Secret has the name it had in 0.1.3")
	}
	mounted := ""
	for _, v := range objects["StatefulSet/stellwerk"].Spec.Template.Spec.Volumes {
		mounted += v.Secret.SecretName
	}
	if _, ok := objects["Secret/"+mounted]; !ok {
		t.Errorf("the pod mounts the Secret %q, which is not there", mounted)
	}
	mine := mustRender(t, chart(t), ownConfig+"existingSecret: mine")
	if v := mine["StatefulSet/stellwerk"].Spec.Template.Spec.Volumes; v[1].Secret.SecretName != "mine" {
		t.Errorf("existingSecret is not mounted: %+v", v)
	}
	// Helm deletes the Secret of the chart when existingSecret is set, and does
	// not take over one that is already there when it is removed again.
	if _, errs := render(t, chart(t), ownConfig+"existingSecret: stellwerk-secrets"); !strings.Contains(errs, "existingSecret") {
		t.Errorf("the name of the chart's own Secret must be refused: %q", errs)
	}
}

func TestOwnConfigWithoutMatrixDelivers(t *testing.T) {
	tgz := chart(t)
	for name, values := range map[string]string{
		"own config only": ownConfig,
		// What it took before to get rid of the example in the defaults.
		"with the nulls of older values files": strings.NewReplacer(
			"targets: { ", "targets: { matrix: null, ", "destinations: { ", "destinations: { alerts: null, ", "sources: { app", "sources: { alertmanager: null, app",
		).Replace(ownConfig),
		"with nulls at any depth": strings.NewReplacer(
			"settings: { url: \"http://ntfy.example.org\"", "accounts: { alerts: null, default: { tags: null } }, settings: { token: null, url: \"http://ntfy.example.org\"",
			"config:\n", "config:\n  ui: null\n  audit: { payload: null }\n  self_ping: null\n", "{ name: all", "{ match: { labels: null }, name: all",
		).Replace(ownConfig),
	} {
		t.Run(name, func(t *testing.T) {
			objects := mustRender(t, tgz, values)
			if c := objects["ConfigMap/stellwerk"].Data["stellwerk.yaml"]; regexp.MustCompile(`matrix|alertmanager|example\.org/|null`).MatchString(c) {
				t.Errorf("the chart added something of its own:\n%s", c)
			}
			got := make(chan string, 1)
			srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				b, _ := io.ReadAll(r.Body)
				got <- string(b)
			}))
			defer srv.Close()
			p := start(t, objects, "STELLWERK_TARGETS__PUSH__SETTINGS__URL="+srv.URL)
			req, _ := http.NewRequest(http.MethodPost, p.url+"/in/app", strings.NewReader(`{"message":"hello"}`))
			req.Header.Set("Authorization", "Bearer app-token")
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("answer %d", resp.StatusCode)
			}
			if b := <-got; !strings.Contains(b, "hello") {
				t.Errorf("delivered %q", b)
			}
		})
	}
}

// The UI shows every message, can send them again and can silence alerts.
func TestUIIsNotOpenToTheCluster(t *testing.T) {
	tgz := chart(t)
	password := strings.Replace(ownConfig, "secrets: { ", "secrets: { ui.password: pw, ", 1)
	for name, c := range map[string]struct {
		values, listen string
		exposed        bool
	}{
		"default":                  {ownConfig, "127.0.0.1:8081", false},
		"password without expose":  {password, "127.0.0.1:8081", false},
		"switched off":             {ownConfig + "ui: { enabled: false }", "", false},
		"exposed with a password":  {password + "ui: { expose: true }", ":8081", true},
		"exposed behind a proxy":   {ownConfig + "ui: { expose: true, protectedBy: oauth2-proxy }", ":8081", true},
		"off wins over listen":     {strings.Replace(ownConfig, "config:\n", "config:\n  ui: { listen: ':8081' }\n", 1) + "ui: { enabled: false }", "", false},
		"off wins over expose":     {ownConfig + "ui: { enabled: false, expose: true }", "", false},
		"own listen does not open": {strings.Replace(ownConfig, "config:\n", "config:\n  ui: { listen: ':8081' }\n", 1), "127.0.0.1:8081", false},
	} {
		t.Run(name, func(t *testing.T) {
			objects := mustRender(t, tgz, c.values)
			var cfg struct{ UI struct{ Listen string } }
			if err := yaml.Unmarshal([]byte(objects["ConfigMap/stellwerk"].Data["stellwerk.yaml"]), &cfg); err != nil {
				t.Fatal(err)
			}
			if cfg.UI.Listen != c.listen {
				t.Errorf("the UI listens on %q, want %q", cfg.UI.Listen, c.listen)
			}
			container := objects["StatefulSet/stellwerk"].Spec.Template.Spec.Containers[0]
			if has(objects["Service/stellwerk"].Spec.Ports, "ui") != c.exposed || has(container.Ports, "ui") != c.exposed {
				t.Errorf("ports of the Service %v, of the container %v, want exposed=%v", objects["Service/stellwerk"].Spec.Ports, container.Ports, c.exposed)
			}
		})
	}
	for _, values := range []string{
		ownConfig + "ui: { expose: true }",
		// "${VAR}" is empty when VAR is not set, and the chart cannot see that.
		strings.Replace(ownConfig, "config:\n", "config:\n  ui: { password: '${UI_PASSWORD}' }\n", 1) + "ui: { expose: true }",
		ownConfig + "existingSecret: mine\nui: { expose: true }",
	} {
		if _, errs := render(t, tgz, values); !strings.Contains(errs, "ui.password") || !strings.Contains(errs, "ui.protectedBy") {
			t.Errorf("an open UI must be refused with the two ways out: %q", errs)
		}
	}
	// An empty value in secrets would win over the password in config.
	for _, empty := range []string{"null", `""`} {
		values := strings.Replace(password, "pw", empty, 1)
		values = strings.Replace(values, "config:\n", "config:\n  ui: { password: pw }\n", 1) + "ui: { expose: true }"
		if _, errs := render(t, tgz, values); !strings.Contains(errs, "ui.password") {
			t.Errorf("an empty password must be refused: %q", errs)
		}
	}
}
