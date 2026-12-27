package diagram

import (
	"encoding/xml"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDiagramsAreTitledSVG(t *testing.T) {
	titles := map[string]string{
		"maintenance-pipeline.svg": "Maintenance pipeline",
		"source-standing.svg":      "Source standing",
		"research-lifecycle.svg":   "Research lifecycle",
	}
	for name, svg := range diagrams() {
		if !strings.Contains(svg, `<title id="title">`+titles[name]+"</title>") {
			t.Errorf("%s: no title %q", name, titles[name])
		}
		// A formatting mistake leaves a %! marker in the output.
		if strings.Contains(svg, "%!") {
			t.Errorf("%s: a coordinate didn't format", name)
		}
		decoder := xml.NewDecoder(strings.NewReader(svg))
		for {
			if _, err := decoder.Token(); errors.Is(err, io.EOF) {
				break
			} else if err != nil {
				t.Errorf("%s: not well-formed XML: %v", name, err)
				break
			}
		}
	}
}

func TestPipelineNamesTheKubernetesRefresh(t *testing.T) {
	svg := pipeline()
	for _, want := range []string{"refresh-kubernetes-versions", "refresh/kubernetes-&lt;version&gt;"} {
		if !strings.Contains(svg, want) {
			t.Errorf("no %q", want)
		}
	}
}

func TestExport(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "assets", "diagrams")
	if err := Export(dir); err != nil {
		t.Fatal(err)
	}
	for name, want := range diagrams() {
		got, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != want {
			t.Errorf("%s doesn't hold the diagram", name)
		}
	}
}
