package binding

import "testing"

func testResolver() *bindingPolicyResolver {
	return &bindingPolicyResolver{
		bindingPolicyToResolution: map[string]*bindingPolicyResolution{"pol1": testResolution()},
	}
}

func TestBindingPolicyResolver_GenerateBinding(t *testing.T) {
	resolver := testResolver()

	if spec := resolver.GenerateBinding("pol1"); spec == nil {
		t.Error("GenerateBinding for known key must not be nil")
	} else if len(spec.Destinations) != 2 || len(spec.Workload.NamespaceScope) != 1 || len(spec.Workload.ClusterScope) != 1 {
		t.Errorf("generated spec wrong: %+v", spec)
	}

	if spec := resolver.GenerateBinding("unknown"); spec != nil {
		t.Errorf("GenerateBinding for unknown key must be nil, got %+v", spec)
	}
}

func TestBindingPolicyResolver_CompareBinding(t *testing.T) {
	resolver := testResolver()
	spec := resolver.GenerateBinding("pol1")

	if !resolver.CompareBinding("pol1", spec) {
		t.Error("CompareBinding with generated spec must be true")
	}
	if resolver.CompareBinding("unknown", spec) {
		t.Error("CompareBinding for unknown key must be false")
	}

	changed := resolver.GenerateBinding("pol1")
	changed.Workload.ClusterScope[0].Name = "other"
	if resolver.CompareBinding("pol1", changed) {
		t.Error("CompareBinding with mutated spec must be false")
	}
}
