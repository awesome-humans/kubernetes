// Package repo lists and reads the content the checks run against. Every path it takes and
// returns is relative to the repository root, with forward slashes, so a finding reads the
// same on any platform.
//
// A content directory that doesn't exist yet lists as empty, because the repository is still
// being set up (PLAN.md). Phase 6 makes a missing opinions/, templates/, or skills/ an error.
package repo

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
)

// The directories and files the checks read.
const (
	OpinionsDir  = "opinions"
	ResearchDir  = "research"
	TemplatesDir = "templates"
	SkillsDir    = "skills"
	AgentsDir    = "agents"
	DiagramsDir  = "assets/diagrams"

	Readme            = "README.md"
	Roster            = "AWESOME-HUMANS.md"
	HouseOpinions     = "HOUSE-OPINIONS.md"
	AgentInstructions = "AGENTS.md"
)

// IsRoot reports whether fsys is this repository's root, which holds AGENTS.md and go.mod.
func IsRoot(fsys fs.FS) bool {
	return IsFile(fsys, AgentInstructions) && IsFile(fsys, "go.mod")
}

// IsFile reports whether name is a regular file.
func IsFile(fsys fs.FS, name string) bool {
	info, err := fs.Stat(fsys, name)
	return err == nil && info.Mode().IsRegular()
}

// IsDir reports whether name is a directory.
func IsDir(fsys fs.FS, name string) bool {
	info, err := fs.Stat(fsys, name)
	return err == nil && info.IsDir()
}

// Read returns a text file with its line endings normalised to LF.
func Read(fsys fs.FS, name string) (string, error) {
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		return "", fmt.Errorf("can't read %s: %w", name, err)
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n"), nil
}

// Opinions returns the opinion files, sorted.
func Opinions(fsys fs.FS) ([]string, error) {
	return FilesIn(fsys, OpinionsDir, ".md")
}

// Research returns the open research topics, sorted.
func Research(fsys fs.FS) ([]string, error) {
	return FilesIn(fsys, ResearchDir, ".md")
}

// Skills returns the names of the directories under skills/, sorted.
func Skills(fsys fs.FS) ([]string, error) {
	entries, err := readDir(fsys, SkillsDir)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() {
			names = append(names, entry.Name())
		}
	}
	return names, nil
}

// Templates returns every file under templates/, sorted.
func Templates(fsys fs.FS) ([]string, error) {
	if !IsDir(fsys, TemplatesDir) {
		return nil, nil
	}
	var files []string
	err := fs.WalkDir(fsys, TemplatesDir, func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.Type().IsRegular() {
			files = append(files, name)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("can't list %s/: %w", TemplatesDir, err)
	}
	return files, nil
}

// WithHeader returns the templates that have a comment header. That's every file but JSON, which
// has no comment syntax (agents/metadata.md).
func WithHeader(templates []string) []string {
	return slices.DeleteFunc(slices.Clone(templates), func(name string) bool {
		return hasExt(name, ".json")
	})
}

// FilesIn returns the files directly under dir with the extension, sorted.
func FilesIn(fsys fs.FS, dir, ext string) ([]string, error) {
	entries, err := readDir(fsys, dir)
	if err != nil {
		return nil, err
	}
	var files []string
	for _, entry := range entries {
		if entry.Type().IsRegular() && hasExt(entry.Name(), ext) {
			files = append(files, path.Join(dir, entry.Name()))
		}
	}
	return files, nil
}

func readDir(fsys fs.FS, dir string) ([]fs.DirEntry, error) {
	entries, err := fs.ReadDir(fsys, dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("can't list %s/: %w", dir, err)
	}
	return entries, nil
}

func hasExt(name, ext string) bool {
	return strings.EqualFold(path.Ext(name), ext)
}
