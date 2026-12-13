package status

import (
	"testing"

	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"

	"github.com/kubestellar/kubestellar/api/control/v1alpha1"
)

func strPtr(s string) *string { return &s }
func boolPtr(b bool) *bool    { return &b }

func stringValue(s string) v1alpha1.Value {
	return v1alpha1.Value{Type: v1alpha1.TypeString, String: strPtr(s)}
}

func TestStatusCombinationRowEqual(t *testing.T) {
	row := func(vals ...v1alpha1.Value) *v1alpha1.StatusCombinationRow {
		return &v1alpha1.StatusCombinationRow{Columns: vals}
	}

	if !statusCombinationRowEqual(row(stringValue("a")), row(stringValue("a"))) {
		t.Error("identical rows must be equal")
	}
	if statusCombinationRowEqual(row(stringValue("a")), row(stringValue("b"))) {
		t.Error("differing string values must not be equal")
	}
	if statusCombinationRowEqual(row(stringValue("a")), row(stringValue("a"), stringValue("b"))) {
		t.Error("differing column counts must not be equal")
	}
	num := func(s string) v1alpha1.Value {
		return v1alpha1.Value{Type: v1alpha1.TypeNumber, Number: strPtr(s)}
	}
	if !statusCombinationRowEqual(row(num("42")), row(num("42"))) {
		t.Error("identical numbers must be equal")
	}
	if statusCombinationRowEqual(row(num("42")), row(num("43"))) {
		t.Error("differing numbers must not be equal")
	}
	if !statusCombinationRowEqual(
		row(v1alpha1.Value{Type: v1alpha1.TypeBool, Bool: boolPtr(true)}),
		row(v1alpha1.Value{Type: v1alpha1.TypeBool, Bool: boolPtr(true)})) {
		t.Error("identical bools must be equal")
	}
	if !statusCombinationRowEqual(
		row(v1alpha1.Value{Type: v1alpha1.TypeNull}),
		row(v1alpha1.Value{Type: v1alpha1.TypeNull})) {
		t.Error("nulls must be equal")
	}
	// Invalid value (string type without pointer) is never equal.
	if statusCombinationRowEqual(row(v1alpha1.Value{Type: v1alpha1.TypeString}), row(v1alpha1.Value{Type: v1alpha1.TypeString})) {
		t.Error("invalid values must not be equal")
	}
	obj := func(raw string) v1alpha1.Value {
		return v1alpha1.Value{Type: v1alpha1.TypeObject, Object: &apiextensionsv1.JSON{Raw: []byte(raw)}}
	}
	if !statusCombinationRowEqual(row(obj(`{"a":1}`)), row(obj(`{"a":1}`))) {
		t.Error("identical objects must be equal")
	}
	if statusCombinationRowEqual(row(obj(`{"a":1}`)), row(obj(`{"a":2}`))) {
		t.Error("differing objects must not be equal")
	}
}

func TestStatusCombinationEqual(t *testing.T) {
	makeCombo := func() *v1alpha1.NamedStatusCombination {
		return &v1alpha1.NamedStatusCombination{
			Name:        "sc1",
			ColumnNames: []string{"col1", "col2"},
			Rows: []v1alpha1.StatusCombinationRow{
				{Columns: []v1alpha1.Value{stringValue("a"), stringValue("1")}},
				{Columns: []v1alpha1.Value{stringValue("b"), stringValue("2")}},
			},
		}
	}

	a := makeCombo()
	if !statusCombinationEqual(a, makeCombo()) {
		t.Error("identical combinations must be equal")
	}

	// Rows are compared as a set: order does not matter.
	reordered := makeCombo()
	reordered.Rows[0], reordered.Rows[1] = reordered.Rows[1], reordered.Rows[0]
	if !statusCombinationEqual(a, reordered) {
		t.Error("row order must not matter")
	}

	different := makeCombo()
	different.Name = "sc2"
	if statusCombinationEqual(a, different) {
		t.Error("differing names must not be equal")
	}

	different = makeCombo()
	different.ColumnNames = []string{"col1"}
	if statusCombinationEqual(a, different) {
		t.Error("differing column names must not be equal")
	}

	different = makeCombo()
	different.Rows = different.Rows[:1]
	if statusCombinationEqual(a, different) {
		t.Error("differing row counts must not be equal")
	}

	different = makeCombo()
	different.Rows[0].Columns[1] = stringValue("9")
	if statusCombinationEqual(a, different) {
		t.Error("differing cell values must not be equal")
	}
}
