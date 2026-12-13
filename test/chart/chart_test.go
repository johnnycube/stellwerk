//go:build chart

// Package chart tests the Helm chart the way people get it: packaged by the
// target the release workflow uses, and rendered by helm. It needs no cluster.
//
//	go test -tags "goolm chart" -v ./test/chart
package chart

import (
	"bytes"
	_ "embed"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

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
	Spec     struct {
		Template struct {
			Spec struct {
				Containers []struct {
					Image string
				}
			}
		}
	}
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
