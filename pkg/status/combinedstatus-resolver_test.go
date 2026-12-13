package status

import (
	"testing"

	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/tools/cache"

	"github.com/kubestellar/kubestellar/api/control/v1alpha1"
	"github.com/kubestellar/kubestellar/pkg/util"
)

func testWorkloadID() util.ObjectIdentifier {
	return util.ObjectIdentifier{
		GVK:        schema.GroupVersionKind{Group: "apps", Version: "v1", Kind: "Deployment"},
		Resource:   "deployments",
		ObjectName: cache.NewObjectName("ns1", "web"),
	}
}

func testResolverWithResolution() (*combinedStatusResolver, util.ObjectIdentifier) {
	id := testWorkloadID()
	resolution := &combinedStatusResolution{
		Name:                      "cs-name",
		StatusCollectorNameToData: map[string]*statusCollectorData{},
	}
	resolver := &combinedStatusResolver{
		bindingNameToResolutions: map[string]map[util.ObjectIdentifier]*combinedStatusResolution{
			"binding1": {id: resolution},
		},
		resolutionNameToKey: map[string]resolutionKey{"cs-name": {"binding1", id}},
	}
	return resolver, id
}

func TestCompareCombinedStatus_NoResolution(t *testing.T) {
	resolver, id := testResolverWithResolution()

	if got := resolver.CompareCombinedStatus("unknown-binding", id, &v1alpha1.CombinedStatus{}); got != nil {
		t.Errorf("unknown binding must return nil, got %+v", got)
	}
	other := testWorkloadID()
	other.ObjectName = cache.NewObjectName("ns1", "other")
	if got := resolver.CompareCombinedStatus("binding1", other, &v1alpha1.CombinedStatus{}); got != nil {
		t.Errorf("unknown object must return nil, got %+v", got)
	}
}

func TestCompareCombinedStatus_Matching(t *testing.T) {
	resolver, id := testResolverWithResolution()
	resolution := resolver.bindingNameToResolutions["binding1"][id]

	// Empty resolution generates a CombinedStatus with no results and
	// five labels; comparing against that generated object returns nil.
	generated := resolution.generateCombinedStatus("binding1", id)
	if got := resolver.CompareCombinedStatus("binding1", id, generated); got != nil {
		t.Errorf("matching status must return nil, got %+v", got)
	}

	// Labels mismatch (status object has none) returns the generated object.
	if got := resolver.CompareCombinedStatus("binding1", id, &v1alpha1.CombinedStatus{}); got == nil {
		t.Error("label mismatch must return generated status")
	} else if got.Name != "cs-name" || len(got.Labels) != 5 {
		t.Errorf("generated status wrong: name=%q labels=%v", got.Name, got.Labels)
	}

	// Results mismatch returns the generated object.
	stale := resolution.generateCombinedStatus("binding1", id)
	stale.Results = append(stale.Results, v1alpha1.NamedStatusCombination{Name: "extra"})
	if got := resolver.CompareCombinedStatus("binding1", id, stale); got == nil {
		t.Error("results mismatch must return generated status")
	}
}
