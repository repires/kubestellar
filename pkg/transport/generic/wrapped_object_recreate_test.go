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

package transport

import (
	"slices"
	"strings"
	"testing"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	k8sschema "k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/sets"
	dynamicfake "k8s.io/client-go/dynamic/fake"
	clienttesting "k8s.io/client-go/testing"
	"k8s.io/klog/v2/ktesting"

	ksapi "github.com/kubestellar/kubestellar/api/control/v1alpha1"
	"github.com/kubestellar/kubestellar/pkg/transport"
	workapi "open-cluster-management.io/api/work/v1"
)

// makeConfigMap returns an unstructured ConfigMap of the given name and UID, the way it would be
// read from the WDS.
func makeConfigMap(name, uid string) *unstructured.Unstructured {
	obj := &unstructured.Unstructured{}
	obj.SetAPIVersion("v1")
	obj.SetKind("ConfigMap")
	obj.SetName(name)
	obj.SetNamespace("recreate")
	obj.SetUID(types.UID(uid))
	return obj
}

func wrapeesOf(objs ...*unstructured.Unstructured) []WrapeeWithUID {
	ans := make([]WrapeeWithUID, 0, len(objs))
	for _, obj := range objs {
		ans = append(ans, WrapeeWithUID{
			Wrapee: transport.NewWrapee(obj, false),
			UID:    string(obj.GetUID()),
		})
	}
	return ans
}

// TestShardWrapperNameIsContentAddressed covers the MaxNumWrapped > 1 path: the name of a
// wrapped object must be a function of which objects it wraps (including their UIDs in the WDS), so
// that (a) recomputing the same workload yields the same names, and (b) an object recreated in the
// WDS (same name, new UID) gets a wrapped object of its own instead of sharing the old one's name.
// Before this the name was a shard ordinal, so a recreate never got a new name and the edge saw an
// in-place update.
func TestShardWrapperNameIsContentAddressed(t *testing.T) {
	_, ctx := ktesting.NewTestContext(t)
	tt := &testTransport{t: t, bindingName: "b1", ctx: ctx}
	vector := &genericTransportController{
		transport:      tt,
		wdsName:        "wds1",
		MaxSizeWrapped: 1 << 20,
		MaxNumWrapped:  1, // one wrapped object per object, to see each object's own name
	}
	binding := &ksapi.Binding{}
	binding.SetName("b1")
	binding.SetUID(types.UID("buid1"))
	kindToResource := func(gk k8sschema.GroupKind) (string, bool) { return "configmaps", true }

	obj1 := makeConfigMap("cm1", "uid-1")
	obj2 := makeConfigMap("cm2", "uid-2")
	tasks, err := vector.wrap(wrapeesOf(obj1, obj2), kindToResource, binding)
	if err != nil {
		t.Fatalf("wrap failed: %v", err)
	}
	names := transportTaskNames(tasks)
	if len(names) != 2 {
		t.Fatalf("expected 2 wrapped objects, got %d", len(names))
	}
	if names[0] == names[1] {
		t.Errorf("expected distinct names for distinct objects, got %q twice", names[0])
	}
	for _, name := range names {
		if !strings.HasPrefix(name, "buid1-wds1-") {
			t.Errorf("wrapped object name %q should start with the binding name and WDS name", name)
		}
	}

	// Same workload again: same names (stability).
	same, err := vector.wrap(wrapeesOf(obj1, obj2), kindToResource, binding)
	if err != nil {
		t.Fatalf("wrap failed: %v", err)
	}
	if sameNames := transportTaskNames(same); !slices.Equal(sameNames, names) {
		t.Errorf("expected the same names when the workload is unchanged, got %v, want %v", sameNames, names)
	}

	// Order of the Binding's workload clauses must not matter.
	reordered, err := vector.wrap(wrapeesOf(obj2, obj1), kindToResource, binding)
	if err != nil {
		t.Fatalf("wrap failed: %v", err)
	}
	reorderedNames := transportTaskNames(reordered)
	if !slices.Equal(slices.Sorted(slices.Values(reorderedNames)), slices.Sorted(slices.Values(names))) {
		t.Errorf("expected the same set of names when the workload order changes, got %v, want %v", reorderedNames, names)
	}

	// A recreate in the WDS: same name, new UID.
	recreated, err := vector.wrap(wrapeesOf(makeConfigMap("cm1", "uid-1b"), obj2), kindToResource, binding)
	if err != nil {
		t.Fatalf("wrap failed: %v", err)
	}
	recreatedNames := transportTaskNames(recreated)
	if recreatedNames[0] == names[0] {
		t.Errorf("recreated object got the old wrapped object name %q", names[0])
	}
	if recreatedNames[1] != names[1] {
		t.Errorf("recreating one object renamed the untouched object's wrapped object from %q to %q", names[1], recreatedNames[1])
	}

	// Adding an object must leave the untouched objects' wrapped objects where they were.
	obj3 := makeConfigMap("cm3", "uid-3")
	withExtra, err := vector.wrap(wrapeesOf(obj1, obj2, obj3), kindToResource, binding)
	if err != nil {
		t.Fatalf("wrap failed: %v", err)
	}
	extraNames := transportTaskNames(withExtra)
	for _, name := range names {
		if !slices.Contains(extraNames, name) {
			t.Errorf("adding an object removed the untouched wrapped object %q (got %v)", name, extraNames)
		}
	}
}

func transportTaskNames(tasks []transportTask) []string {
	ans := make([]string, 0, len(tasks))
	for _, task := range tasks {
		ans = append(ans, task.ObjU.GetName())
	}
	return ans
}

// TestShardedWrapperNameIsContentAddressed covers the sharded path (MaxNumWrapped > 1) with more
// than one object per wrapped object. Names must depend only on which objects (and their WDS UIDs)
// a wrapped object holds, not on the order the work was listed in, so that (a) an unchanged workload
// converges to the same names, and (b) an object recreated in the WDS gets a new wrapped object
// rather than sharing the old one's name.
func TestShardedWrapperNameIsContentAddressed(t *testing.T) {
	_, ctx := ktesting.NewTestContext(t)
	tt := &testTransport{t: t, bindingName: "b1", ctx: ctx}
	vector := &genericTransportController{
		transport:      tt,
		wdsName:        "wds1",
		MaxSizeWrapped: 1 << 20,
		MaxNumWrapped:  2,
	}
	binding := &ksapi.Binding{}
	binding.SetName("b1")
	binding.SetUID(types.UID("buid1"))
	kindToResource := func(gk k8sschema.GroupKind) (string, bool) { return "configmaps", true }

	a := makeConfigMap("cm-a", "uid-a")
	b := makeConfigMap("cm-b", "uid-b")
	c := makeConfigMap("cm-c", "uid-c")

	tasks, err := vector.wrap(wrapeesOf(a, b, c), kindToResource, binding)
	if err != nil {
		t.Fatalf("wrap failed: %v", err)
	}
	names := transportTaskNames(tasks)
	if len(names) != 2 {
		t.Fatalf("expected 2 wrapped objects, got %d: %v", len(names), names)
	}
	wa, wb, wc := wrapeesOf(a)[0], wrapeesOf(b)[0], wrapeesOf(c)[0]
	wantFirst := "b1-wds1-" + shardNameHash([]string{
		"uid-a|" + wa.GetID().String(),
		"uid-b|" + wb.GetID().String(),
	})
	wantSecond := "b1-wds1-" + shardNameHash([]string{"uid-c|" + wc.GetID().String()})
	if !slices.Contains(names, wantFirst) || !slices.Contains(names, wantSecond) {
		t.Errorf("unexpected shard names: got %v, want to contain %q and %q", names, wantFirst, wantSecond)
	}
	if wantFirst == wantSecond {
		t.Errorf("expected distinct names for distinct shards, both %q", wantFirst)
	}

	again, err := vector.wrap(wrapeesOf(a, b, c), kindToResource, binding)
	if err != nil {
		t.Fatalf("wrap failed: %v", err)
	}
	if againNames := transportTaskNames(again); !slices.Equal(againNames, names) {
		t.Errorf("expected the same names when the workload is unchanged, got %v, want %v", againNames, names)
	}

	// Recreating an object in the WDS changes the name of the wrapped object holding it.
	aRecreated := makeConfigMap("cm-a", "uid-a2")
	recreated, err := vector.wrap(wrapeesOf(aRecreated, b, c), kindToResource, binding)
	if err != nil {
		t.Fatalf("wrap failed: %v", err)
	}
	recreatedNames := transportTaskNames(recreated)
	if slices.Contains(recreatedNames, names[0]) {
		t.Errorf("recreated object kept the old wrapped object name %q", names[0])
	}
	if !slices.Contains(recreatedNames, names[1]) {
		t.Errorf("recreating one object renamed the wrapped object of the untouched objects %q (got %v)", names[1], recreatedNames)
	}
}

// TestPropagateDeletesStaleBeforeCreate covers issue #4063: when a WDS recreate changes the name
// of a wrapped object, the stale ManifestWork must be deleted, and gone from the ITS, before its
// replacement is created. Otherwise the edge's work agent can apply the new ManifestWork first,
// which writes the new spec into the old object (an in-place update) rather than replacing it with
// a new object — exactly what the issue reports on StatefulSets.
func TestPropagateDeletesStaleBeforeCreate(t *testing.T) {
	_, ctx := ktesting.NewTestContext(t)
	gvr := workapi.GroupVersion.WithResource("manifestworks")
	makeMW := func(namespace, name string) *unstructured.Unstructured {
		mw := &unstructured.Unstructured{}
		mw.SetAPIVersion(workapi.GroupVersion.String())
		mw.SetKind("ManifestWork")
		mw.SetNamespace(namespace)
		mw.SetName(name)
		return mw
	}
	stale := makeMW("wec1", "old")
	kept := makeMW("wec1", "kept")
	itsClient := dynamicfake.NewSimpleDynamicClient(runtime.NewScheme(), stale.DeepCopy(), kept.DeepCopy())
	var order []string
	record := func(action string) clienttesting.ReactionFunc {
		return func(a clienttesting.Action) (bool, runtime.Object, error) {
			switch at := a.(type) {
			case clienttesting.DeleteAction:
				order = append(order, action+":"+at.GetName())
			case clienttesting.CreateAction:
				order = append(order, action+":"+at.GetObject().(metav1.Object).GetName())
			}
			return false, nil, nil // fall through to the object tracker
		}
	}
	itsClient.PrependReactor("delete", "manifestworks", record("delete"))
	itsClient.PrependReactor("create", "manifestworks", record("create"))
	ctlr := &genericTransportController{
		transportClient:  itsClient,
		wrappedObjectGVR: gvr,
		transport:        &testTransport{},
	}
	destToDesired := func(dest ksapi.Destination) ([]transportTask, bool) {
		switch dest.ClusterId {
		case "wec1":
			return []transportTask{{ObjU: makeMW("wec1", "new")}, {ObjU: makeMW("wec1", "kept")}}, true
		}
		return nil, false
	}
	current := &unstructured.UnstructuredList{Items: []unstructured.Unstructured{*stale, *kept}}
	dests := []ksapi.Destination{{ClusterId: "wec1"}}
	if err := ctlr.propagateWrappedObjectToClusters(ctx, destToDesired, nil, current, dests); err != nil {
		t.Fatalf("propagate failed: %v", err)
	}
	wantOrder := []string{"delete:old", "create:new"}
	if !slices.Equal(order, wantOrder) {
		t.Errorf("expected operations in order %v, got %v", wantOrder, order)
	}
	if _, err := itsClient.Resource(gvr).Namespace("wec1").Get(ctx, "old", metav1.GetOptions{}); !apierrors.IsNotFound(err) {
		t.Errorf("expected the stale wrapped object to be gone, got err=%v", err)
	}
	for _, name := range []string{"new", "kept"} {
		if _, err := itsClient.Resource(gvr).Namespace("wec1").Get(ctx, name, metav1.GetOptions{}); err != nil {
			t.Errorf("expected wrapped object %q to exist, got err=%v", name, err)
		}
	}
	// Everything desired was handled, so nothing must be left for the caller's cleanup pass.
	if len(current.Items) != 0 {
		t.Errorf("expected current list to be drained of handled objects, got %d left", len(current.Items))
	}
}

// TestDeleteStaleWrappedObjectsKeepsDesired only asserts which wrapped objects the stale-pass
// touches: names in the desired set survive, everything else in the same destination is deleted.
func TestDeleteStaleWrappedObjectsKeepsDesired(t *testing.T) {
	_, ctx := ktesting.NewTestContext(t)
	gvr := workapi.GroupVersion.WithResource("manifestworks")
	makeMW := func(namespace, name string) *unstructured.Unstructured {
		mw := &unstructured.Unstructured{}
		mw.SetAPIVersion(workapi.GroupVersion.String())
		mw.SetKind("ManifestWork")
		mw.SetNamespace(namespace)
		mw.SetName(name)
		return mw
	}
	kept := makeMW("wec1", "desired")
	otherDest := makeMW("wec2", "desired")
	itsClient := dynamicfake.NewSimpleDynamicClient(runtime.NewScheme(), kept.DeepCopy(), otherDest.DeepCopy(), makeMW("wec1", "stale"))
	ctlr := &genericTransportController{transportClient: itsClient, wrappedObjectGVR: gvr, transport: &testTransport{}}
	current := &unstructured.UnstructuredList{Items: []unstructured.Unstructured{*kept, *otherDest, *makeMW("wec1", "stale")}}
	destToDesiredNames := map[string]sets.Set[string]{
		"wec1": sets.New[string]("desired"),
		"wec2": sets.New[string]("desired"),
	}
	if err := ctlr.deleteStaleWrappedObjects(ctx, current, destToDesiredNames); err != nil {
		t.Fatalf("deleteStaleWrappedObjects failed: %v", err)
	}
	if _, err := itsClient.Resource(gvr).Namespace("wec1").Get(ctx, "desired", metav1.GetOptions{}); err != nil {
		t.Errorf("expected desired wrapped object to survive, got err=%v", err)
	}
	if _, err := itsClient.Resource(gvr).Namespace("wec2").Get(ctx, "desired", metav1.GetOptions{}); err != nil {
		t.Errorf("expected wrapped object of another destination to survive, got err=%v", err)
	}
	if _, err := itsClient.Resource(gvr).Namespace("wec1").Get(ctx, "stale", metav1.GetOptions{}); !apierrors.IsNotFound(err) {
		t.Errorf("expected stale wrapped object to be deleted, got err=%v", err)
	}
}
