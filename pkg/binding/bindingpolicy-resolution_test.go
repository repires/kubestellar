package binding

import (
	"testing"

	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/util/sets"
	"k8s.io/client-go/tools/cache"

	"github.com/kubestellar/kubestellar/api/control/v1alpha1"
	"github.com/kubestellar/kubestellar/pkg/util"
)

func testObjectIdentifiers() (util.ObjectIdentifier, util.ObjectIdentifier) {
	namespaced := util.ObjectIdentifier{
		GVK:        schema.GroupVersionKind{Group: "apps", Version: "v1", Kind: "Deployment"},
		Resource:   "deployments",
		ObjectName: cache.NewObjectName("ns1", "web"),
	}
	clusterScoped := util.ObjectIdentifier{
		GVK:        schema.GroupVersionKind{Version: "v1", Kind: "ConfigMap"},
		Resource:   "configmaps",
		ObjectName: cache.NewObjectName("", "cfg"),
	}
	return namespaced, clusterScoped
}

func testResolution() *bindingPolicyResolution {
	namespaced, clusterScoped := testObjectIdentifiers()
	return &bindingPolicyResolution{
		objectIdentifierToData: map[util.ObjectIdentifier]*ObjectData{
			namespaced: {
				UID:             "uid-1",
				ResourceVersion: "100",
				Modulation: DownsyncModulationFromExternal(v1alpha1.DownsyncModulation{
					CreateOnly:       true,
					StatusCollectors: []string{"sc1"},
				}),
			},
			clusterScoped: {
				UID:             "uid-2",
				ResourceVersion: "200",
				Modulation:      ZeroDownsyncModulation(),
			},
		},
		destinations: sets.New("wec2", "wec1"),
	}
}

func TestDestinationsMatch(t *testing.T) {
	tests := []struct {
		name  string
		set   sets.Set[string]
		dests []v1alpha1.Destination
		want  bool
	}{
		{"both empty", sets.New[string](), nil, true},
		{"exact match", sets.New("wec1", "wec2"), []v1alpha1.Destination{{ClusterId: "wec1"}, {ClusterId: "wec2"}}, true},
		{"length mismatch", sets.New("wec1"), []v1alpha1.Destination{{ClusterId: "wec1"}, {ClusterId: "wec2"}}, false},
		{"unknown destination", sets.New("wec1", "wec2"), []v1alpha1.Destination{{ClusterId: "wec1"}, {ClusterId: "wec9"}}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := destinationsMatch(tc.set, tc.dests); got != tc.want {
				t.Errorf("destinationsMatch(%v, %v) = %v, want %v", tc.set, tc.dests, got, tc.want)
			}
		})
	}
}

func TestBindingPolicyResolution_ToBindingSpec(t *testing.T) {
	spec := testResolution().toBindingSpec()

	if len(spec.Destinations) != 2 || spec.Destinations[0].ClusterId != "wec1" || spec.Destinations[1].ClusterId != "wec2" {
		t.Errorf("destinations not sorted/set as expected: %+v", spec.Destinations)
	}
	if len(spec.Workload.NamespaceScope) != 1 {
		t.Fatalf("want 1 namespace-scoped clause, got %d", len(spec.Workload.NamespaceScope))
	}
	ns := spec.Workload.NamespaceScope[0]
	if ns.Namespace != "ns1" || ns.Name != "web" || ns.ResourceVersion != "100" ||
		ns.GroupVersionResource.Group != "apps" || ns.GroupVersionResource.Resource != "deployments" {
		t.Errorf("namespace clause wrong: %+v", ns.NamespaceScopeDownsyncObject)
	}
	if !ns.CreateOnly || len(ns.StatusCollectors) != 1 || ns.StatusCollectors[0] != "sc1" {
		t.Errorf("namespace modulation wrong: %+v", ns.DownsyncModulation)
	}
	if len(spec.Workload.ClusterScope) != 1 {
		t.Fatalf("want 1 cluster-scoped clause, got %d", len(spec.Workload.ClusterScope))
	}
	cs := spec.Workload.ClusterScope[0]
	if cs.Name != "cfg" || cs.ResourceVersion != "200" || cs.GroupVersionResource.Resource != "configmaps" {
		t.Errorf("cluster clause wrong: %+v", cs.ClusterScopeDownsyncObject)
	}
}

func TestBindingPolicyResolution_MatchesBindingSpec(t *testing.T) {
	resolution := testResolution()
	spec := resolution.toBindingSpec()
	if !resolution.matchesBindingSpec(spec) {
		t.Error("round-trip toBindingSpec must match")
	}

	changed := resolution.toBindingSpec()
	changed.Workload.NamespaceScope[0].ResourceVersion = "999"
	if resolution.matchesBindingSpec(changed) {
		t.Error("resourceVersion change must not match")
	}

	changed = resolution.toBindingSpec()
	changed.Workload.NamespaceScope[0].CreateOnly = false
	if resolution.matchesBindingSpec(changed) {
		t.Error("modulation change must not match")
	}

	changed = resolution.toBindingSpec()
	changed.Destinations = changed.Destinations[:1]
	if resolution.matchesBindingSpec(changed) {
		t.Error("destination change must not match")
	}
}

func TestBindingObjectRefToDataFromWorkload(t *testing.T) {
	resolution := testResolution()
	spec := resolution.toBindingSpec()
	got := bindingObjectRefToDataFromWorkload(&spec.Workload)

	if len(got) != 2 {
		t.Fatalf("want 2 entries, got %d: %v", len(got), got)
	}
	namespaced, clusterScoped := testObjectIdentifiers()
	nsRef := objectRef{GroupVersionResource: namespaced.GVR(), ObjectName: namespaced.ObjectName}
	data, ok := got[nsRef]
	if !ok {
		t.Fatalf("missing entry for %v", nsRef)
	}
	if data.ResourceVersion != "100" || !data.Modulation.CreateOnly {
		t.Errorf("namespace data wrong: %+v", data)
	}
	csRef := objectRef{GroupVersionResource: clusterScoped.GVR(), ObjectName: clusterScoped.ObjectName}
	if _, ok := got[csRef]; !ok {
		t.Errorf("missing entry for %v", csRef)
	}
}
