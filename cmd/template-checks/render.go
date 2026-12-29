package main

import (
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"

	"sigs.k8s.io/kustomize/api/konfig"
	"sigs.k8s.io/kustomize/api/krusty"
	"sigs.k8s.io/kustomize/kyaml/filesys"

	"github.com/awesome-humans/kubernetes/internal/house"
	"github.com/awesome-humans/kubernetes/internal/repo"
)

// A manifest is what a reader applies: a kustomization once it's built, or a YAML file that no
// kustomization covers.
type manifest struct {
	name    string // The kustomization's directory, or the file.
	profile string // The house profile whose copy this is, or "" for the default copy.
	yaml    []byte
}

func (m manifest) copyName() string {
	if m.profile == "" {
		return "none"
	}
	return m.profile
}

func (m manifest) String() string {
	if m.profile == "" {
		return m.name
	}
	return m.name + " (house:" + m.profile + ")"
}

// render builds every template as the default copy, then as the copy of each house profile that
// changes it.
func render(fsys fs.FS) ([]manifest, []string, error) {
	names, err := repo.Templates(fsys)
	if err != nil {
		return nil, nil, err
	}
	if len(names) == 0 {
		return nil, []string{"no files found under " + repo.TemplatesDir + "/"}, nil
	}

	texts := map[string]string{}
	var profiles []string
	for _, name := range names {
		if texts[name], err = repo.Read(fsys, name); err != nil {
			return nil, nil, err
		}
		found, findings := house.Profiles(name, texts[name])
		if len(findings) > 0 {
			return nil, findings, nil
		}
		profiles = append(profiles, found...)
	}
	slices.Sort(profiles)

	var manifests []manifest
	var findings []string
	defaults := map[string]string{}
	used := map[string]bool{}
	for _, profile := range append([]string{""}, slices.Compact(profiles)...) {
		copied, found, err := renderCopy(names, texts, profile, used)
		if err != nil {
			return nil, nil, err
		}
		findings = append(findings, found...)
		for _, m := range copied {
			if profile == "" {
				defaults[m.name] = string(m.yaml)
			} else if defaults[m.name] == string(m.yaml) {
				continue
			}
			manifests = append(manifests, m)
		}
	}
	// A house region can list a file that the default copy doesn't, so this waits for every copy. A
	// failed build stops before it has read every file, so its own finding comes first.
	if len(findings) == 0 {
		for _, name := range names {
			if !used[name] {
				findings = append(findings, fmt.Sprintf("%s: no kustomization uses this file, so nothing checks it", name))
			}
		}
	}
	if len(findings) == 0 && len(manifests) == 0 {
		findings = append(findings, "no manifests found under "+repo.TemplatesDir+"/")
	}
	return manifests, findings, nil
}

// renderCopy builds one copy of the templates. It adds to used each file that the copy's
// kustomizations read, and each file outside them, which needs no kustomization.
func renderCopy(names []string, texts map[string]string, profile string, used map[string]bool) (manifests []manifest, findings []string, err error) {
	files := &recorder{FileSystem: filesys.MakeFsInMemory(), read: used}
	var kustomizations []string
	for _, name := range names {
		if err := files.WriteFile("/"+name, []byte(house.Copy(name, texts[name], profile))); err != nil {
			return nil, nil, fmt.Errorf("can't copy %s: %w", name, err)
		}
		if slices.Contains(konfig.RecognizedKustomizationFileNames(), path.Base(name)) {
			kustomizations = append(kustomizations, path.Dir(name))
		}
	}

	for _, dir := range kustomizations {
		m := manifest{name: dir, profile: profile}
		built, err := krusty.MakeKustomizer(krusty.MakeDefaultOptions()).Run(files, "/"+dir)
		if err == nil {
			m.yaml, err = built.AsYaml()
		}
		if err != nil {
			findings = append(findings, fmt.Sprintf("%s: kustomize build failed: %v", m, err))
			continue
		}
		manifests = append(manifests, m)
	}

	for _, name := range names {
		inside := slices.ContainsFunc(kustomizations, func(dir string) bool { return strings.HasPrefix(name, dir+"/") })
		if inside {
			continue
		}
		used[name] = true
		if slices.Contains([]string{".yaml", ".yml"}, path.Ext(name)) {
			manifests = append(manifests, manifest{name, profile, []byte(house.Copy(name, texts[name], profile))})
		}
	}
	return manifests, findings, nil
}

// A recorder notes which files Kustomize reads, to find one that no kustomization lists.
type recorder struct {
	filesys.FileSystem
	read map[string]bool
}

func (r *recorder) ReadFile(name string) ([]byte, error) {
	r.read[strings.TrimPrefix(path.Clean("/"+name), "/")] = true
	return r.FileSystem.ReadFile(name)
}
