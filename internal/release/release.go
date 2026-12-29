// Package release records the Kubernetes minor versions the opinions can target: the latest
// stable one, and each one Kubernetes still supports. The Kubernetes release watch workflow
// opens a pull request when the record changes.
package release

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v4"
)

// SnapshotFile is the committed record, relative to the repository root.
const SnapshotFile = ".github/state/kubernetes-releases.json"

// Kubernetes maintains its three most recent minor versions, so fewer means a bad download.
const minSupported = 3

var (
	stablePattern = regexp.MustCompile(`^v(1\.[0-9]{1,4})\.[0-9]{1,4}$`)
	minorPattern  = regexp.MustCompile(`^1\.([0-9]{1,4})$`)
)

// Patch releases are left out, because targets: names a minor version.
type snapshot struct {
	Latest    string            `json:"latest"`
	Supported map[string]string `json:"supported"` // The end-of-life date of each minor version.
}

type schedule struct {
	Schedules []struct {
		Release       string `yaml:"release"`
		EndOfLifeDate string `yaml:"endOfLifeDate"`
	} `yaml:"schedules"`
}

// Update rewrites the snapshot under root from downloaded copies of stable.txt and schedule.yaml.
// On any error, it leaves the snapshot as it was.
func Update(root, stableFile, scheduleFile string, today time.Time) error {
	stable, err := os.ReadFile(stableFile)
	if err != nil {
		return fmt.Errorf("can't read the stable version: %w", err)
	}
	schedule, err := os.ReadFile(scheduleFile)
	if err != nil {
		return fmt.Errorf("can't read the release schedule: %w", err)
	}
	data, err := build(stable, schedule, today)
	if err != nil {
		return err
	}
	if err := replace(filepath.Join(root, filepath.FromSlash(SnapshotFile)), data); err != nil {
		return fmt.Errorf("can't write the snapshot: %w", err)
	}
	return nil
}

// Supported returns the supported minor versions in the committed snapshot, oldest first.
func Supported(fsys fs.FS) ([]string, error) {
	data, err := fs.ReadFile(fsys, SnapshotFile)
	if err != nil {
		return nil, fmt.Errorf("can't read the snapshot: %w", err)
	}
	var parsed snapshot
	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil, fmt.Errorf("can't parse %s: %w", SnapshotFile, err)
	}
	numbers := map[string]int{}
	for minor := range parsed.Supported {
		if numbers[minor], err = minorNumber(minor); err != nil {
			return nil, fmt.Errorf("%s: %w", SnapshotFile, err)
		}
	}
	if len(numbers) < minSupported {
		return nil, fmt.Errorf("%s lists %d supported versions, want at least %d", SnapshotFile, len(numbers), minSupported)
	}
	return slices.SortedFunc(maps.Keys(numbers), func(a, b string) int { return numbers[a] - numbers[b] }), nil
}

// replace swaps in a complete new file with the old one's mode, so a failed write can't leave
// file cut short.
func replace(file string, data []byte) (err error) {
	info, err := os.Stat(file)
	if err != nil {
		return err
	}
	temp, err := os.CreateTemp(filepath.Dir(file), filepath.Base(file)+".*.tmp")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			temp.Close() // Fails harmlessly when it's already closed.
			os.Remove(temp.Name())
		}
	}()
	if _, err := temp.Write(data); err != nil {
		return err
	}
	if err := temp.Chmod(info.Mode().Perm()); err != nil {
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Rename(temp.Name(), file)
}

// build returns the snapshot as JSON. Every value in it has matched a version or date pattern.
func build(stable, scheduleYAML []byte, today time.Time) ([]byte, error) {
	match := stablePattern.FindStringSubmatch(strings.TrimSpace(string(stable)))
	if match == nil {
		return nil, fmt.Errorf("stable.txt isn't a stable version: %.40q", stable)
	}
	latest := match[1]
	latestNumber, err := minorNumber(latest)
	if err != nil {
		return nil, err
	}

	var parsed schedule
	if err := yaml.Unmarshal(scheduleYAML, &parsed); err != nil {
		return nil, fmt.Errorf("can't parse schedule.yaml: %w", err)
	}
	// ISO 8601 dates sort as text.
	now := today.UTC().Format(time.DateOnly)
	seen := map[string]bool{}
	supported := map[string]string{}
	for _, entry := range parsed.Schedules {
		number, err := minorNumber(entry.Release)
		if err != nil {
			return nil, err
		}
		if _, err := time.Parse(time.DateOnly, entry.EndOfLifeDate); err != nil {
			return nil, fmt.Errorf("schedule.yaml has no valid end-of-life date for %s: %.40q", entry.Release, entry.EndOfLifeDate)
		}
		if seen[entry.Release] {
			return nil, fmt.Errorf("schedule.yaml lists %s twice", entry.Release)
		}
		seen[entry.Release] = true
		// The schedule lists a version days before its release, and can keep one for weeks after
		// its end of life.
		if number <= latestNumber && entry.EndOfLifeDate >= now {
			supported[entry.Release] = entry.EndOfLifeDate
		}
	}

	if len(supported) < minSupported {
		return nil, fmt.Errorf("schedule.yaml lists %d supported versions up to %s, want at least %d", len(supported), latest, minSupported)
	}
	for i := range len(supported) {
		if minor := fmt.Sprintf("1.%d", latestNumber-i); supported[minor] == "" {
			return nil, fmt.Errorf("schedule.yaml has no supported %s, but supports an older version", minor)
		}
	}

	data, err := json.MarshalIndent(snapshot{Latest: latest, Supported: supported}, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("can't encode the snapshot: %w", err)
	}
	return append(data, '\n'), nil
}

func minorNumber(minor string) (int, error) {
	match := minorPattern.FindStringSubmatch(minor)
	if match == nil {
		return 0, fmt.Errorf("not a minor version: %.40q", minor)
	}
	return strconv.Atoi(match[1])
}
