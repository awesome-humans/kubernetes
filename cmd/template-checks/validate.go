package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/serializer"
	utilyaml "k8s.io/apimachinery/pkg/util/yaml"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/pod-security-admission/admission"
	"k8s.io/pod-security-admission/api"
	"k8s.io/pod-security-admission/policy"

	"github.com/awesome-humans/kubernetes/internal/check"
)

// strict rejects a field that the API doesn't have and a key that appears twice, as
// kubectl's --validate=strict does.
var strict = serializer.NewCodecFactory(scheme.Scheme, serializer.EnableStrict).UniversalDeserializer()

// validate checks each manifest without an API server. It knows the API as the pinned Kubernetes
// Go packages define it, so a field that only a newer version has is a finding until they catch up.
func validate(fsys fs.FS) (check.Report, error) {
	report := check.Report{Failure: "Template validation failed:"}
	manifests, findings, err := render(fsys)
	if err != nil {
		return report, err
	}
	report.Findings = findings

	podSecurity, err := policy.NewEvaluator(policy.DefaultChecks(), nil)
	if err != nil {
		return report, fmt.Errorf("can't load the Pod Security checks: %w", err)
	}
	restricted := api.LevelVersion{Level: api.LevelRestricted, Version: api.LatestVersion()}

	count := 0
	for _, m := range manifests {
		documents, err := split(m.yaml)
		if err != nil {
			report.Findings = append(report.Findings, fmt.Sprintf("%s: %v", m, err))
			continue
		}
		if len(documents) == 0 {
			report.Findings = append(report.Findings, fmt.Sprintf("%s: holds no objects", m))
		}
		for i, document := range documents {
			object, _, err := strict.Decode(document, nil, nil)
			if err != nil {
				report.Findings = append(report.Findings, fmt.Sprintf("%s: object %d: %v", m, i+1, err))
			}
			if object == nil {
				continue
			}
			count++
			metadata, spec := podOf(object)
			if spec == nil {
				continue
			}
			result := policy.AggregateCheckResults(podSecurity.EvaluatePod(restricted, metadata, spec))
			if !result.Allowed {
				report.Findings = append(report.Findings, fmt.Sprintf("%s: object %d: the Pod isn't at the restricted Pod Security level: %s", m, i+1, result.ForbiddenDetail()))
			}
		}
	}
	report.Summary = fmt.Sprintf("All %d templates build and decode strictly (%d objects), and every Pod meets the restricted Pod Security level.", len(manifests), count)
	return report, nil
}

// split returns the YAML documents that hold more than comments.
func split(text []byte) ([][]byte, error) {
	reader := utilyaml.NewYAMLReader(bufio.NewReader(bytes.NewReader(text)))
	var documents [][]byte
	for {
		document, err := reader.Read()
		if errors.Is(err, io.EOF) {
			return documents, nil
		}
		if err != nil {
			return nil, fmt.Errorf("can't split the YAML: %w", err)
		}
		content, err := utilyaml.ToJSON(document)
		if err != nil {
			return nil, fmt.Errorf("can't parse the YAML: %w", err)
		}
		if string(content) != "null" {
			documents = append(documents, document)
		}
	}
}

// podOf returns the Pod that an object is or makes, or nil when it makes none.
func podOf(object runtime.Object) (*metav1.ObjectMeta, *corev1.PodSpec) {
	metadata, spec, err := admission.DefaultPodSpecExtractor{}.ExtractPodSpec(object)
	if err != nil {
		return nil, nil // It isn't a kind with a Pod.
	}
	return metadata, spec
}
