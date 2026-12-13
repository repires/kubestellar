/*
Copyright 2024 The KubeStellar Authors.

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

func pvcWrapee(createOnly bool) transport.Wrapee {
	obj := &unstructured.Unstructured{}
	obj.SetAPIVersion("v1")
	obj.SetKind("PersistentVolumeClaim")
	obj.SetNamespace("default")
	obj.SetName("data")
	return transport.Wrapee{Object: obj, CreateOnly: createOnly}
}

func TestWrapObjectsPVCUsesSSA(t *testing.T) {
	ocm := NewOCMTransport()
	kindToResource := func(schema.GroupKind) string { return "persistentvolumeclaims" }

	wrapped := ocm.WrapObjects([]transport.Wrapee{pvcWrapee(false)}, kindToResource)
	mw, ok := wrapped.(*workv1.ManifestWork)
	if !ok {
		t.Fatalf("WrapObjects returned %T, want *ManifestWork", wrapped)
	}
	if len(mw.Spec.ManifestConfigs) != 1 {
		t.Fatalf("PVC must get exactly one ManifestConfig, got %d", len(mw.Spec.ManifestConfigs))
	}
	strategy := mw.Spec.ManifestConfigs[0].UpdateStrategy
	if strategy == nil || strategy.Type != workv1.UpdateStrategyTypeServerSideApply {
		t.Fatalf("PVC strategy = %+v, want ServerSideApply", strategy)
	}
	if strategy.ServerSideApply == nil || len(strategy.ServerSideApply.IgnoreFields) != 1 {
		t.Fatalf("PVC SSA config missing ignoreFields: %+v", strategy.ServerSideApply)
	}
	ignore := strategy.ServerSideApply.IgnoreFields[0]
	if ignore.Condition != workv1.IgnoreFieldsConditionOnSpokePresent {
		t.Errorf("condition = %q, want %q", ignore.Condition, workv1.IgnoreFieldsConditionOnSpokePresent)
	}
	wantPaths := []string{".spec.storageClassName", ".spec.volumeName", ".spec.volumeAttributesClassName"}
	if len(ignore.JSONPaths) != len(wantPaths) {
		t.Fatalf("JSONPaths = %v, want %v", ignore.JSONPaths, wantPaths)
	}
	for i, want := range wantPaths {
		if ignore.JSONPaths[i] != want {
			t.Errorf("JSONPaths[%d] = %q, want %q", i, ignore.JSONPaths[i], want)
		}
	}
}

func TestWrapObjectsPVCCreateOnlyWins(t *testing.T) {
	ocm := NewOCMTransport()
	kindToResource := func(schema.GroupKind) string { return "persistentvolumeclaims" }

	wrapped := ocm.WrapObjects([]transport.Wrapee{pvcWrapee(true)}, kindToResource)
	mw := wrapped.(*workv1.ManifestWork)
	if len(mw.Spec.ManifestConfigs) != 1 {
		t.Fatalf("want 1 ManifestConfig, got %d", len(mw.Spec.ManifestConfigs))
	}
	strategy := mw.Spec.ManifestConfigs[0].UpdateStrategy
	if strategy == nil || strategy.Type != workv1.UpdateStrategyTypeCreateOnly {
		t.Fatalf("CreateOnly PVC strategy = %+v, want CreateOnly", strategy)
	}
}

func TestWrapObjectsNonPVCNoStrategy(t *testing.T) {
	ocm := NewOCMTransport()
	kindToResource := func(schema.GroupKind) string { return "configmaps" }

	obj := &unstructured.Unstructured{}
	obj.SetAPIVersion("v1")
	obj.SetKind("ConfigMap")
	obj.SetNamespace("default")
	obj.SetName("cfg")

	wrapped := ocm.WrapObjects([]transport.Wrapee{{Object: obj}}, kindToResource)
	mw := wrapped.(*workv1.ManifestWork)
	if len(mw.Spec.ManifestConfigs) != 0 {
		t.Fatalf("non-PVC must get no ManifestConfig, got %d", len(mw.Spec.ManifestConfigs))
	}
}
