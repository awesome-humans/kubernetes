package release

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

const valid = `schedules:
- release: "1.38"
  endOfLifeDate: "2028-02-28"
- release: "1.37"
  endOfLifeDate: "2027-10-28"
- release: "1.36"
  endOfLifeDate: "2027-06-28"
- release: "1.35"
  endOfLifeDate: "2027-02-28"
`

const want = `{
  "latest": "1.38",
  "supported": {
    "1.35": "2027-02-28",
    "1.36": "2027-06-28",
    "1.37": "2027-10-28",
    "1.38": "2028-02-28"
  }
}
`

func day(t *testing.T, date string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.DateOnly, date)
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}

func TestBuild(t *testing.T) {
	without135 := strings.Replace(want, "    \"1.35\": \"2027-02-28\",\n", "", 1)
	tests := []struct {
		name, stable, schedule, today, want string
	}{
		{"supported versions", "v1.38.0", valid, "2026-12-27", want},
		{"a patch release changes nothing", "v1.38.7\n", valid, "2026-12-27", want},
		{"a version listed before its release", "v1.38.0", strings.Replace(valid, "schedules:\n", "schedules:\n- release: \"1.39\"\n  endOfLifeDate: \"2028-06-28\"\n", 1), "2026-12-27", want},
		{"supported on its end-of-life date", "v1.38.0", valid, "2027-02-28", want},
		{"still listed after its end of life", "v1.38.0", valid, "2027-03-01", without135},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := build([]byte(test.stable), []byte(test.schedule), day(t, test.today))
			if err != nil {
				t.Fatalf("build() error = %v", err)
			}
			if string(got) != test.want {
				t.Errorf("build() = %s, want %s", got, test.want)
			}
		})
	}
}

func TestUpdateWritesSnapshot(t *testing.T) {
	root := t.TempDir()
	stable := filepath.Join(root, "stable.txt")
	schedule := filepath.Join(root, "schedule.yaml")
	committed := filepath.Join(root, filepath.FromSlash(SnapshotFile))
	if err := os.MkdirAll(filepath.Dir(committed), 0o755); err != nil {
		t.Fatal(err)
	}
	for file, content := range map[string]string{stable: "v1.38.0", schedule: valid, committed: "{}\n"} {
		if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	before, err := os.Stat(committed)
	if err != nil {
		t.Fatal(err)
	}
	if err := Update(root, stable, schedule, day(t, "2026-12-27")); err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	after, err := os.Stat(committed)
	if err != nil {
		t.Fatal(err)
	}
	if after.Mode() != before.Mode() {
		t.Errorf("Update() changed the mode from %v to %v", before.Mode(), after.Mode())
	}
	got, err := os.ReadFile(committed)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("Update() wrote %s, want %s", got, want)
	}
}

func TestReplaceRemovesTemporaryFileOnError(t *testing.T) {
	dir := t.TempDir()
	// A file can't be renamed over a directory, whoever runs the test.
	target := filepath.Join(dir, "snapshot.json")
	if err := os.Mkdir(target, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := replace(target, []byte(want)); err == nil {
		t.Error("replace() succeeded, want an error")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || !entries[0].IsDir() {
		t.Errorf("replace() left %v, want only the directory it couldn't replace", entries)
	}
}

func TestUpdateLeavesSnapshotOnBadDownload(t *testing.T) {
	const html = "<!DOCTYPE html><html><body>Sign in</body></html>"
	replace := func(old, new string) string { return strings.Replace(valid, old, new, 1) }
	tests := []struct {
		name, stable, schedule string
	}{
		{"empty stable.txt", "", valid},
		{"HTML for stable.txt", html, valid},
		{"pre-release", "v1.39.0-rc.1", valid},
		{"a second line in stable.txt", "v1.38.0\nchanged=true", valid},
		{"empty schedule", "v1.38.0", ""},
		{"HTML for the schedule", "v1.38.0", html},
		{"invalid YAML", "v1.38.0", valid + "- release: \"1.34\n"},
		{"renamed list", "v1.38.0", replace("schedules:", "releases:")},
		{"truncated schedule", "v1.38.0", valid[:strings.Index(valid, "- release: \"1.36\"")]},
		{"latest version missing", "v1.39.0", valid},
		{"gap in the versions", "v1.38.0", replace(`"1.37"`, `"1.33"`)},
		{"duplicate version", "v1.38.0", replace(`"1.37"`, `"1.38"`)},
		{"missing end-of-life date", "v1.38.0", replace("  endOfLifeDate: \"2027-10-28\"\n", "")},
		{"impossible date", "v1.38.0", replace("2027-10-28", "2027-13-28")},
		{"shell in a version", "v1.38.0", replace(`"1.37"`, `"1.37$(id)"`)},
		{"newline in a version", "v1.38.0", replace(`"1.37"`, `"1.37\nEOF"`)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			write := func(name, content string) string {
				t.Helper()
				file := filepath.Join(root, filepath.FromSlash(name))
				if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
				return file
			}
			committed := write(SnapshotFile, want)
			err := Update(root, write("stable.txt", test.stable), write("schedule.yaml", test.schedule), day(t, "2026-12-27"))
			if err == nil {
				t.Error("Update() succeeded, want an error")
			}
			got, readErr := os.ReadFile(committed)
			if readErr != nil {
				t.Fatal(readErr)
			}
			if string(got) != want {
				t.Errorf("the snapshot changed to %s", got)
			}
		})
	}
}

func TestSupported(t *testing.T) {
	tests := []struct{ name, snapshot, want, wantErr string }{
		{"sorted by number, not text", `{"latest": "1.101", "supported": {"1.101": "x", "1.99": "x", "1.100": "x"}}`, "1.99 1.100 1.101", ""},
		{"too few", `{"latest": "1.38", "supported": {"1.38": "x"}}`, "", "lists 1 supported versions, want at least 3"},
		{"not a version", `{"supported": {"1.38": "x", "1.37": "x", "../x": "x"}}`, "", "not a minor version"},
		{"not JSON", "<html>", "", "can't parse"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := Supported(fstest.MapFS{SnapshotFile: {Data: []byte(test.snapshot)}})
			if test.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), test.wantErr) {
					t.Errorf("Supported() error = %v, want %q", err, test.wantErr)
				}
				return
			}
			if err != nil || strings.Join(got, " ") != test.want {
				t.Errorf("Supported() = %q, %v, want %q", got, err, test.want)
			}
		})
	}
	if _, err := Supported(fstest.MapFS{}); err == nil {
		t.Error("Supported() without a snapshot returned no error")
	}
}
