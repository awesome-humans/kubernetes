package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"sync"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	utilyaml "k8s.io/apimachinery/pkg/util/yaml"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/restmapper"
	"sigs.k8s.io/controller-runtime/pkg/envtest"

	"github.com/awesome-humans/kubernetes/internal/check"
	"github.com/awesome-humans/kubernetes/internal/release"
)

const (
	// envtestIndex lists each envtest archive with its SHA-512 checksum, which envtest checks. The
	// commit pins them all. When the snapshot in .github/state/ gains a version that this commit
	// doesn't list, the check fails: move the pin to the commit that adds the version, once its
	// archive is at least two weeks old. Renovate doesn't bump this pin, because it can't tell how
	// old an archive is.
	envtestIndex = "https://raw.githubusercontent.com/kubernetes-sigs/controller-tools/" + envtestCommit + "/envtest-releases.yaml"
	// Adds 1.38.0, published 2026-12-21. Pinning it before it was two weeks old is a one-off
	// exception, because the templates target 1.38.
	envtestCommit = "003c7571533184de7dff0577f106ae6866de4388"

	namespace = "templates"
)

// The dry-run options that kubectl apply --dry-run=server --validate=strict sends.
var dryRunOptions = metav1.CreateOptions{DryRun: []string{metav1.DryRunAll}, FieldValidation: metav1.FieldValidationStrict}

// dryRun starts an API server for each supported minor version, all at once, and dry-runs every
// template against each.
func dryRun(ctx context.Context, fsys fs.FS, args []string) (check.Report, error) {
	report := check.Report{Failure: "Template dry run failed:"}
	versions, err := release.Supported(fsys)
	if err != nil {
		return report, err
	}
	manifests, findings, err := render(fsys)
	if err != nil || len(findings) > 0 {
		report.Findings = findings
		return report, err
	}
	// Each commit has its own directory, so moving the pin never reuses an older download.
	binaries, err := filepath.Abs(filepath.Join(args[0], envtestCommit))
	if err != nil {
		return report, err
	}

	results := make([][]string, len(versions))
	failures := make([]error, len(versions))
	var group sync.WaitGroup
	for i, version := range versions {
		group.Go(func() {
			results[i], failures[i] = dryRunOn(ctx, version, binaries, manifests)
		})
	}
	group.Wait()
	for i, version := range versions {
		if failures[i] != nil {
			failures[i] = fmt.Errorf("on Kubernetes %s: %w", version, failures[i])
		}
		report.Findings = append(report.Findings, results[i]...)
	}
	report.Summary = fmt.Sprintf("All %d templates pass a strict server-side dry run on Kubernetes %v.", len(manifests), versions)
	return report, errors.Join(failures...)
}

// dryRunOn starts one API server, checks the manifests, and stops it again whatever happens.
func dryRunOn(ctx context.Context, version, binaries string, manifests []manifest) (findings []string, err error) {
	// Without an explicit false, USE_EXISTING_CLUSTER=true in the environment would point this at
	// the current kubectl context.
	existing := false
	server := &envtest.Environment{
		UseExistingCluster:           &existing,
		DownloadBinaryAssets:         true,
		DownloadBinaryAssetsVersion:  version,
		DownloadBinaryAssetsIndexURL: envtestIndex,
		BinaryAssetsDirectory:        binaries,
		ControlPlaneStartTimeout:     time.Minute,
		ControlPlaneStopTimeout:      time.Minute,
	}
	defer func() {
		if stopErr := server.Stop(); stopErr != nil {
			err = errors.Join(err, fmt.Errorf("can't stop the API server: %w", stopErr))
		}
	}()
	config, err := server.Start()
	if err != nil {
		return nil, fmt.Errorf("can't start the API server: %w", err)
	}

	warnings := &collector{}
	config.WarningHandler = warnings
	typed, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, err
	}
	client, err := newClient(config, typed, warnings)
	if err != nil {
		return nil, err
	}
	// enforce rejects a Pod below the level, and warn reports a workload that would make one.
	_, err = typed.CoreV1().Namespaces().Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{
		Name:   namespace,
		Labels: map[string]string{"pod-security.kubernetes.io/enforce": "restricted", "pod-security.kubernetes.io/warn": "restricted"},
	}}, metav1.CreateOptions{})
	if err != nil {
		return nil, fmt.Errorf("can't create the namespace: %w", err)
	}

	for _, m := range manifests {
		found, err := client.check(ctx, m)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", m, err)
		}
		for _, finding := range found {
			findings = append(findings, fmt.Sprintf("%s, on Kubernetes %s: %s", m, version, finding))
		}
	}
	return findings, ctx.Err()
}

type client struct {
	dynamic  dynamic.Interface
	mapper   meta.RESTMapper
	warnings *collector
}

func newClient(config *rest.Config, typed kubernetes.Interface, warnings *collector) (*client, error) {
	untyped, err := dynamic.NewForConfig(config)
	if err != nil {
		return nil, err
	}
	resources, err := restmapper.GetAPIGroupResources(typed.Discovery())
	if err != nil {
		return nil, fmt.Errorf("can't list the API's resources: %w", err)
	}
	return &client{untyped, restmapper.NewDiscoveryRESTMapper(resources), warnings}, nil
}

// check dry-runs each object in the manifest.
func (c *client) check(ctx context.Context, m manifest) (findings []string, err error) {
	documents, err := split(m.yaml)
	if err != nil {
		return nil, err
	}
	for _, document := range documents {
		content, err := utilyaml.ToJSON(document)
		if err != nil {
			return nil, err
		}
		object := &unstructured.Unstructured{}
		if err := object.UnmarshalJSON(content); err != nil {
			findings = append(findings, err.Error())
			continue
		}
		name := object.GetKind() + " " + object.GetName()
		c.warnings.take() // Drop what discovery logged.
		if err := c.create(ctx, object); err != nil {
			findings = append(findings, name+": "+err.Error())
		}
		// The API server only warns about a deprecated API version, and about a workload whose Pods
		// the namespace's Pod Security level would reject.
		for _, warning := range c.warnings.take() {
			findings = append(findings, name+": warning: "+warning)
		}
	}
	return findings, nil
}

func (c *client) create(ctx context.Context, object *unstructured.Unstructured) error {
	kind := object.GroupVersionKind()
	mapping, err := c.mapper.RESTMapping(kind.GroupKind(), kind.Version)
	if err != nil {
		return err
	}
	var target dynamic.ResourceInterface = c.dynamic.Resource(mapping.Resource)
	if mapping.Scope.Name() == meta.RESTScopeNameNamespace {
		in := object.GetNamespace()
		if in == "" {
			in = namespace
		}
		target = c.dynamic.Resource(mapping.Resource).Namespace(in)
	}
	_, err = target.Create(ctx, object, dryRunOptions)
	return err
}

// A collector keeps the warnings the API server sends.
type collector struct {
	mutex    sync.Mutex
	warnings []string
}

func (c *collector) HandleWarningHeader(_ int, _, text string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.warnings = append(c.warnings, text)
}

func (c *collector) take() []string {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	taken := c.warnings
	c.warnings = nil
	return taken
}
