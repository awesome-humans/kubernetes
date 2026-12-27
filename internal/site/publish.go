package site

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

func (s *site) writeJSON(p page, document any) {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(document); err != nil {
		s.report("can't encode %s: %v", p, err)
		return
	}
	s.write(p, string(p), out.String())
}

// publish writes the files into a temporary directory in out, then moves it to out/kubernetes/,
// so that never holds half a run. Other ecosystems might have staged beside it, so it replaces
// nothing else.
func publish(out string, files map[page]file) (err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("can't stage the site: %w", err)
		}
	}()
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	work, err := os.MkdirTemp(out, "."+ecosystem+"-")
	if err != nil {
		return err
	}
	keep := false
	defer func() {
		if !keep {
			err = errors.Join(err, os.RemoveAll(work))
		}
	}()

	staged := filepath.Join(work, "staged")
	for p, f := range files {
		name := filepath.Join(staged, filepath.FromSlash(string(p)))
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(name, []byte(f.content), 0o644); err != nil {
			return err
		}
	}

	// The last output moves aside until the new one is in place, so that a failed move can put
	// it back.
	target, previous := filepath.Join(out, ecosystem), filepath.Join(work, "previous")
	if err := os.Rename(target, previous); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := os.Rename(staged, target); err != nil {
		if restore := os.Rename(previous, target); restore != nil && !errors.Is(restore, fs.ErrNotExist) {
			keep = true
			return errors.Join(err, fmt.Errorf("the last output is in %s: %w", previous, restore))
		}
		return err
	}
	return nil
}
