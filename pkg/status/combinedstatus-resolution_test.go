package status

import (
	"context"
	"testing"

	"github.com/kubestellar/kubestellar/api/control/v1alpha1"
	"github.com/kubestellar/kubestellar/pkg/util"

	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/util/sets"
	"k8s.io/client-go/tools/cache"
)

func resolution() *combinedStatusResolution {
	return &combinedStatusResolution{
		Name:                      "test-wid",
		workloadObjectUID:         "uid-1",
		StatusCollectorNameToData: map[string]*statusCollectorData{},
		CollectionDestinations:    sets.New[string](),
	}
}

func oid() util.ObjectIdentifier {
	return util.ObjectIdentifier{
		GVK:        schema.GroupVersionKind{Group: "apps", Version: "v1", Kind: "Deployment"},
		Resource:   "deployments",
		ObjectName: cache.ObjectName{Namespace: "ns1", Name: "web"},
	}
}

func TestGenerateCombinedStatusEmpty(t *testing.T) {
	r := resolution()
	cs := r.generateCombinedStatus("bind1", oid())
	if cs.Name != "test-wid" {
		t.Errorf("Name=%q want test-wid", cs.Name)
	}
	if len(cs.Results) != 0 {
		t.Errorf("Results len=%d want 0", len(cs.Results))
	}
	if len(cs.OwnerReferences) != 1 {
		t.Errorf("OwnerReferences len=%d want 1", len(cs.OwnerReferences))
	}
}

func TestGenerateCombinedStatusNilCollectorSkipped(t *testing.T) {
	r := resolution()
	r.StatusCollectorNameToData["sc1"] = nil
	r.StatusCollectorNameToData["sc2"] = &statusCollectorData{
		collectorSpec: &v1alpha1.StatusCollectorSpec{},
		WECToData:     map[string]*workStatusData{},
	}
	cs := r.generateCombinedStatus("bind1", oid())
	if len(cs.Results) != 1 || cs.Results[0].Name != "sc2" {
		t.Errorf("Results=%+v want only sc2", cs.Results)
	}
}

func TestCompareCombinedStatusEqual(t *testing.T) {
	r := resolution()
	cs := r.generateCombinedStatus("bind1", oid())
	// Labels must match exactly for equality (compareCombinedStatus checks validateCombinedStatusLabels).
	// generateCombinedStatus already ran addLabelsToCombinedStatus, so feed it back.
	got := r.compareCombinedStatus(cs, "bind1", oid())
	if got != nil {
		t.Errorf("compare returned %v want nil (equal)", got)
	}
}

func TestCompareCombinedStatusDifferentLength(t *testing.T) {
	r := resolution()
	r.StatusCollectorNameToData["sc1"] = &statusCollectorData{
		collectorSpec: &v1alpha1.StatusCollectorSpec{},
		WECToData:     map[string]*workStatusData{},
	}
	generated := r.generateCombinedStatus("bind1", oid())
	generated.Results = append(generated.Results, v1alpha1.NamedStatusCombination{Name: "extra"})
	got := r.compareCombinedStatus(generated, "bind1", oid())
	if got == nil {
		t.Errorf("compare returned nil want non-nil (length differs)")
	}
}

func TestEvaluateWorkStatusNilContent(t *testing.T) {
	ce, err := newCELEvaluator()
	if err != nil {
		t.Fatalf("newCELEvaluator: %v", err)
	}
	r := resolution()
	wid := oid()
	scData := &statusCollectorData{
		collectorSpec: &v1alpha1.StatusCollectorSpec{},
		WECToData: map[string]*workStatusData{
			"wec1": {},
		},
	}
	r.StatusCollectorNameToData["sc1"] = scData
	r.CollectionDestinations["wec1"] = struct{}{}

	updated := r.evaluateWorkStatus(context.Background(), ce, wid, "bind1", "wec1", nil)
	if !updated {
		t.Errorf("evaluateWorkStatus(nil) = false, want true (entry removed)")
	}
	if _, ok := scData.WECToData["wec1"]; ok {
		t.Errorf("WECToData still has wec1 after nil content")
	}
	// second nil: nothing to remove
	updated2 := r.evaluateWorkStatus(context.Background(), ce, wid, "bind1", "wec1", nil)
	if updated2 {
		t.Errorf("evaluateWorkStatus(nil) second call = true, want false")
	}
}

func TestEvaluateWorkStatusAgainstCollectorNoFilter(t *testing.T) {
	ce, err := newCELEvaluator()
	if err != nil {
		t.Fatalf("newCELEvaluator: %v", err)
	}
	scData := &statusCollectorData{
		collectorSpec: &v1alpha1.StatusCollectorSpec{},
		WECToData:     map[string]*workStatusData{},
	}
	content := map[string]interface{}{"readyReplicas": int64(2)}
	updated := evaluateWorkStatusAgainstStatusCollectorWriteLocked(ce, "wec1", content, scData)
	if !updated {
		t.Errorf("updated=false want true")
	}
}

func TestEvaluateWorkStatusAgainstCollectorFilterFalse(t *testing.T) {
	ce, err := newCELEvaluator()
	if err != nil {
		t.Fatalf("newCELEvaluator: %v", err)
	}
	filterExpr := v1alpha1.Expression("obj.spec.replicas > 100")
	scData := &statusCollectorData{
		collectorSpec: &v1alpha1.StatusCollectorSpec{
			Filter: &filterExpr,
		},
		WECToData: map[string]*workStatusData{
			"wec1": {},
		},
	}
	content := map[string]interface{}{"obj": map[string]interface{}{"spec": map[string]interface{}{"replicas": int64(1)}}}
	updated := evaluateWorkStatusAgainstStatusCollectorWriteLocked(ce, "wec1", content, scData)
	if !updated {
		t.Errorf("updated=false want true (filter false removes entry)")
	}
	if _, ok := scData.WECToData["wec1"]; ok {
		t.Errorf("wec1 should be removed when filter false")
	}
}
