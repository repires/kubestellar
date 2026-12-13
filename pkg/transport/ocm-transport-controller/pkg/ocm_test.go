/*
Copyright 2026 The KubeStellar Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package ocm

import (
	"testing"

	workv1 "open-cluster-management.io/api/work/v1"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"

	"github.com/kubestellar/kubestellar/pkg/transport"
)

func newObject(gvk schema.GroupVersionKind, namespace, name string) *unstructured.Unstructured {
	obj := &unstructured.Unstructured{}
	obj.SetGroupVersionKind(gvk)
	obj.SetNamespace(namespace)
	obj.SetName(name)
	return obj
}

var testKindToResource = func(gk schema.GroupKind) string {
	switch gk {
	case schema.GroupKind{Group: "", Kind: "ConfigMap"}:
		return "configmaps"
	case schema.GroupKind{Group: "", Kind: "Service"}:
		return "services"
	case schema.GroupKind{Group: "apps", Kind: "Deployment"}:
		return "deployments"
	default:
		return ""
	}
}

func wrap(t *testing.T, wrapees []transport.Wrapee, kindToResource func(schema.GroupKind) string) *workv1.ManifestWork {
	t.Helper()
	manifestWork, ok := NewOCMTransport().WrapObjects(wrapees, kindToResource).(*workv1.ManifestWork)
	if !ok {
		t.Fatalf("expected *workv1.ManifestWork")
	}
	if manifestWork.Kind != wrappedObjectKind || manifestWork.APIVersion != wrappedObjectAPIVersion {
		t.Errorf("unexpected TypeMeta: got %s / %s", manifestWork.Kind, manifestWork.APIVersion)
	}
	if len(manifestWork.Spec.Workload.Manifests) != len(wrapees) {
		t.Errorf("expected %d manifests, got %d", len(wrapees), len(manifestWork.Spec.Workload.Manifests))
	}
	return manifestWork
}

func TestWrapObjectsServiceServerSideApply(t *testing.T) {
	serviceGVK := schema.GroupVersionKind{Group: "", Version: "v1", Kind: "Service"}
	wrapees := []transport.Wrapee{
		// Non-Service without CreateOnly: no config, OCM default Update applies.
		transport.NewWrapee(newObject(schema.GroupVersionKind{Group: "", Version: "v1", Kind: "ConfigMap"}, "default", "cm"), false),
		transport.NewWrapee(newObject(schema.GroupVersionKind{Group: "apps", Version: "v1", Kind: "Deployment"}, "default", "deploy"), false),
		// Service without CreateOnly: ServerSideApply.
		transport.NewWrapee(newObject(serviceGVK, "default", "svc"), false),
		// Service with CreateOnly: CreateOnly wins.
		transport.NewWrapee(newObject(serviceGVK, "default", "svc-create-only"), true),
	}

	manifestWork := wrap(t, wrapees, testKindToResource)
	configs := manifestWork.Spec.ManifestConfigs
	if len(configs) != 2 {
		t.Fatalf("expected 2 manifest configs, got %d: %+v", len(configs), configs)
	}

	svc := configs[0]
	if svc.ResourceIdentifier != (workv1.ResourceIdentifier{Group: "", Resource: "services", Namespace: "default", Name: "svc"}) {
		t.Errorf("Service config identifier mismatch: %+v", svc.ResourceIdentifier)
	}
	if svc.UpdateStrategy == nil || svc.UpdateStrategy.Type != workv1.UpdateStrategyTypeServerSideApply {
		t.Errorf("Service config strategy = %+v, want ServerSideApply", svc.UpdateStrategy)
	}

	svcCO := configs[1]
	if svcCO.ResourceIdentifier.Name != "svc-create-only" {
		t.Errorf("CreateOnly Service config name = %q", svcCO.ResourceIdentifier.Name)
	}
	if svcCO.UpdateStrategy == nil || svcCO.UpdateStrategy.Type != workv1.UpdateStrategyTypeCreateOnly {
		t.Errorf("CreateOnly Service strategy = %+v, want CreateOnly", svcCO.UpdateStrategy)
	}
}

func TestWrapObjectsServiceNilKindToResource(t *testing.T) {
	serviceGVK := schema.GroupVersionKind{Group: "", Version: "v1", Kind: "Service"}
	wrapees := []transport.Wrapee{
		transport.NewWrapee(newObject(serviceGVK, "default", "svc"), false),
	}

	manifestWork := wrap(t, wrapees, nil)
	if len(manifestWork.Spec.ManifestConfigs) != 1 {
		t.Fatalf("expected 1 manifest config, got %d", len(manifestWork.Spec.ManifestConfigs))
	}
	cfg := manifestWork.Spec.ManifestConfigs[0]
	if cfg.ResourceIdentifier.Resource != "" {
		t.Errorf("expected empty resource with nil kindToResource, got %q", cfg.ResourceIdentifier.Resource)
	}
	if cfg.UpdateStrategy == nil || cfg.UpdateStrategy.Type != workv1.UpdateStrategyTypeServerSideApply {
		t.Errorf("strategy = %+v, want ServerSideApply", cfg.UpdateStrategy)
	}
}
