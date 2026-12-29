package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/awesome-humans/kubernetes/internal/release"
)

// just dry-run-templates sets ENVTEST_BINARIES to the directory it downloaded the API servers to.
// Without it there's no API server to test against, so just verify skips this test.
func TestDryRunRejects(t *testing.T) {
	binaries := os.Getenv("ENVTEST_BINARIES")
	if binaries == "" {
		t.Skip("ENVTEST_BINARIES isn't set: run just dry-run-templates")
	}
	versions, err := release.Supported(os.DirFS(filepath.Join("..", "..")))
	if err != nil {
		t.Fatal(err)
	}
	latest := versions[len(versions)-1]

	tests := []struct {
		name, yaml string
		want       []string // Each finding contains the text at its index.
	}{
		{"valid", deployment, nil},
		{"unknown-field", strings.Replace(deployment, "  selector:", "  replica: 2\n  selector:", 1), []string{`unknown field "spec.replica"`}},
		{"value-that-only-the-server-rejects", strings.Replace(deployment, "labels: {app: web}", "labels: {app: other}", 1), []string{"`selector` does not match template `labels`"}},
		{"pod-that-can-run-as-root", strings.Replace(deployment, "        runAsNonRoot: true\n", "", 1), []string{`warning: would violate PodSecurity "restricted:latest"`}},
		{"root-pod", "apiVersion: v1\nkind: Pod\nmetadata:\n  name: web\nspec:\n  containers:\n    - name: web\n      image: registry.example.com/web\n", []string{`is forbidden: violates PodSecurity "restricted:latest"`}},
		{"version-no-longer-served", "apiVersion: batch/v1beta1\nkind: CronJob\nmetadata:\n  name: old\n", []string{`no matches for kind "CronJob" in version "batch/v1beta1"`}},
		{"deprecated-version", "apiVersion: v1\nkind: Endpoints\nmetadata:\n  name: old\n", []string{"warning: v1 Endpoints is deprecated"}},
	}
	var manifests []manifest
	for _, test := range tests {
		manifests = append(manifests, manifest{name: test.name, yaml: []byte(test.yaml)})
	}
	// A real context must never be reached, whatever the environment asks for.
	t.Setenv("USE_EXISTING_CLUSTER", "true")
	t.Setenv("KUBECONFIG", filepath.Join(t.TempDir(), "missing"))
	findings, err := dryRunOn(t.Context(), latest, filepath.Join(binaries, envtestCommit), manifests)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range tests {
		var got []string
		for _, finding := range findings {
			if strings.HasPrefix(finding, test.name+", ") {
				got = append(got, finding)
			}
		}
		if len(got) != len(test.want) {
			t.Errorf("%s: findings = %q, want %d", test.name, got, len(test.want))
			continue
		}
		for i, want := range test.want {
			if !strings.Contains(got[i], want) {
				t.Errorf("%s: finding = %q, want it to contain %q", test.name, got[i], want)
			}
		}
	}
}

func TestDryRunNeedsAPinnedVersion(t *testing.T) {
	binaries := os.Getenv("ENVTEST_BINARIES")
	if binaries == "" {
		t.Skip("ENVTEST_BINARIES isn't set: run just dry-run-templates")
	}
	_, err := dryRunOn(t.Context(), "1.999", t.TempDir(), nil)
	if err == nil || !strings.Contains(err.Error(), "index does not have 1.999 stable versions") {
		t.Errorf("error = %v, want it to say that the index doesn't have the version", err)
	}
}
