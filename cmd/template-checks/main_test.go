package main

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/awesome-humans/kubernetes/internal/check"
)

const (
	kustomization = "apiVersion: kustomize.config.k8s.io/v1beta1\nkind: Kustomization\nresources:\n  - web.yaml\n"
	deployment    = `apiVersion: apps/v1
kind: Deployment
metadata:
  name: web
spec:
  selector:
    matchLabels: {app: web}
  template:
    metadata:
      labels: {app: web}
    spec:
      securityContext:
        runAsNonRoot: true
        seccompProfile: {type: RuntimeDefault}
      containers:
        - name: web
          image: registry.example.com/web
          securityContext:
            allowPrivilegeEscalation: false
            capabilities: {drop: [ALL]}
`
)

// templates returns a repository with one kustomization, for a test to break.
func templates(more map[string]string) fstest.MapFS {
	fsys := fstest.MapFS{
		"templates/app/kustomization.yaml": {Data: []byte(kustomization)},
		"templates/app/web.yaml":           {Data: []byte(deployment)},
	}
	for name, text := range more {
		fsys[name] = &fstest.MapFile{Data: []byte(text)}
	}
	return fsys
}

func web(old, new string) map[string]string {
	return map[string]string{"templates/app/web.yaml": strings.Replace(deployment, old, new, 1)}
}

func TestValidate(t *testing.T) {
	const region = "# house:alice begin\n          # **House:** An example.\n          bogus: 1\n          # house:alice end\n"
	tests := []struct {
		name string
		fsys fstest.MapFS
		want []string // Each finding contains the text at its index.
	}{
		{"valid", templates(nil), nil},
		{"valid file on its own", templates(map[string]string{"templates/job.yaml": "# Comment\n---\n" + deployment}), nil},
		{"unknown field", templates(web("  selector:", "  replica: 2\n  selector:")), []string{`templates/app: object 1: strict decoding error: unknown field "spec.replica"`}},
		{"key that appears twice", templates(map[string]string{"templates/job.yaml": strings.Replace(deployment, "kind: Deployment\n", "kind: Deployment\nkind: Deployment\n", 1)}), []string{`key "kind" already set in map`}},
		{"unknown kind", templates(web("kind: Deployment", "kind: Deploymint")), []string{`no kind "Deploymint" is registered`}},
		{"container that can run as root", templates(web("        runAsNonRoot: true\n", "")), []string{"templates/app: object 1: the Pod isn't at the restricted Pod Security level: runAsNonRoot != true (pod or container \"web\" must set securityContext.runAsNonRoot=true"}},
		{"kustomization that lists a missing file", templates(map[string]string{"templates/app/kustomization.yaml": kustomization + "  - gone.yaml\n"}), []string{"templates/app: kustomize build failed: "}},
		{"kustomization with an unknown field", templates(map[string]string{"templates/app/kustomization.yaml": kustomization + "resorces: []\n"}), []string{`unknown field "resorces"`}},
		{"file that no kustomization lists", templates(map[string]string{"templates/app/extra.yaml": deployment}), []string{"templates/app/extra.yaml: no kustomization uses this file"}},
		{"file that only a profile's kustomization lists", templates(map[string]string{
			"templates/app/kustomization.yaml": kustomization + "  # house:alice begin\n  # **House:** An example.\n  - extra.yaml\n  # house:alice end\n",
			"templates/app/extra.yaml":         strings.Replace(deployment, "name: web", "name: extra", 1),
		}), nil},
		{"file that no profile's kustomization lists", templates(map[string]string{
			"templates/app/kustomization.yaml": kustomization + "# house:alice begin\n# **House:** An example.\nnamePrefix: alice-\n# house:alice end\n",
			"templates/app/extra.yaml":         deployment,
		}), []string{"templates/app/extra.yaml: no kustomization uses this file"}},
		{"only comments", templates(map[string]string{"templates/job.yaml": "# Nothing\n"}), []string{"templates/job.yaml: holds no objects"}},
		{"house region that breaks only its own copy", templates(web("          image:", "          "+region+"          image:")), []string{"templates/app (house:alice): object 1: strict decoding error"}},
		{"nothing but a schema", fstest.MapFS{"templates/schema.json": {Data: []byte("{}")}}, []string{"no manifests found under templates/"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			report, err := validate(test.fsys)
			if err != nil {
				t.Fatal(err)
			}
			if len(report.Findings) != len(test.want) {
				t.Fatalf("findings = %q, want %d", report.Findings, len(test.want))
			}
			for i, want := range test.want {
				if !strings.Contains(report.Findings[i], want) {
					t.Errorf("finding = %q, want it to contain %q", report.Findings[i], want)
				}
			}
		})
	}
}

// One API server that can't start mustn't hide what the others found.
func TestRunPrintsFindingsBeforeAnError(t *testing.T) {
	const name = "finds-and-fails"
	commands[name] = command{run: func(context.Context, fs.FS, []string) (check.Report, error) {
		return check.Report{Failure: "Failed:", Findings: []string{"a finding"}, Summary: "All passed."}, errors.New("no server")
	}}
	t.Cleanup(func() { delete(commands, name) })
	root := t.TempDir()
	for _, file := range []string{"AGENTS.md", "go.mod"} {
		if err := os.WriteFile(filepath.Join(root, file), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	var output strings.Builder // Both streams, to check their order.
	if got := run(t.Context(), []string{name, root}, &output, &output); got != exitFindings {
		t.Errorf("exit code = %d, want %d", got, exitFindings)
	}
	if want := "Failed:\n  - a finding\nfinds-and-fails: no server\n"; output.String() != want {
		t.Errorf("output = %q, want %q", output.String(), want)
	}
}

func TestRunExitCodes(t *testing.T) {
	// root writes a repository, because run opens a directory.
	root := func(files map[string]string) string {
		dir := t.TempDir()
		for name, text := range files {
			file := filepath.Join(dir, name)
			if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return dir
	}
	base := map[string]string{"AGENTS.md": "", "go.mod": ""}
	with := func(name, text string) map[string]string {
		return map[string]string{"AGENTS.md": "", "go.mod": "", name: text}
	}
	clean := root(with("templates/web.yaml", deployment))
	missing := root(base)
	tests := []struct {
		name string
		args []string
		want int
	}{
		{"clean", []string{"validate-templates", clean}, 0},
		{"rendered", []string{"render-templates", clean, filepath.Join(t.TempDir(), "out")}, 0},
		{"findings", []string{"validate-templates", root(with("templates/web.yaml", "kind: Nothing\n"))}, 1},
		{"no templates directory", []string{"validate-templates", missing}, 1},
		{"no templates directory to render", []string{"render-templates", missing, t.TempDir()}, 1},
		{"no release snapshot", []string{"dry-run-templates", clean, t.TempDir()}, 1},
		{"wrong directory", []string{"validate-templates", t.TempDir()}, 2},
		{"unknown check", []string{"validate-everything", clean}, 2},
		{"no root", []string{"validate-templates"}, 2},
		{"no output directory", []string{"render-templates", clean}, 2},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := run(t.Context(), test.args, io.Discard, io.Discard); got != test.want {
				t.Errorf("run(%q) = %d, want %d", test.args, got, test.want)
			}
		})
	}
}
