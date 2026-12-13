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

package status

import (
	"testing"

	"github.com/google/cel-go/common/types/ref"
	"github.com/kubestellar/kubestellar/api/control/v1alpha1"
)

// mockCELEvaluator returns a new CEL evaluator for testing.
func mockCELEvaluator(t *testing.T) *celEvaluator {
	t.Helper()
	e, err := newCELEvaluator()
	if err != nil {
		t.Fatalf("failed to create CEL evaluator: %v", err)
	}
	return e
}

func TestNewCELEvaluator(t *testing.T) {
	e, err := newCELEvaluator()
	if err != nil {
		t.Fatalf("newCELEvaluator() failed: %v", err)
	}
	if e == nil {
		t.Fatal("newCELEvaluator() returned nil evaluator")
	}
	if e.env == nil {
		t.Fatal("CEL environment is nil")
	}
}

func TestCheckExpression_Nil(t *testing.T) {
	e := mockCELEvaluator(t)

	err := e.CheckExpression(nil)
	if err != nil {
		t.Errorf("CheckExpression(nil) returned error: %v", err)
	}
}

func TestCheckExpression_Valid(t *testing.T) {
	e := mockCELEvaluator(t)

	testCases := []struct {
		name       string
		expression string
	}{
		{"simple boolean", "true"},
		{"comparison", "obj.metadata.name == 'nginx'"},
		{"numeric comparison", "obj.spec.replicas > 3"},
		{"string contains", "'nginx' in obj.metadata.labels.app"},
		{"map access", "obj.metadata.labels['app']"},
		{"nested field", "obj.status.conditions[0].type"},
		{"function call", "obj.spec.replicas.size() > 0"},
		{"logical and", "obj.spec.replicas > 0 && obj.metadata.name != ''"},
		{"logical or", "obj.metadata.name == 'nginx' || obj.metadata.name == 'apache'"},
		{"returned variable", "returned.status.readyReplicas > 0"},
		{"inventory variable", "inventory['key'] == 'value'"},
		{"propagation variable", "propagation.generation > 5"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			expr := v1alpha1.Expression(tc.expression)
			err := e.CheckExpression(&expr)
			if err != nil {
				t.Errorf("CheckExpression(%q) returned error: %v", tc.expression, err)
			}
		})
	}
}

func TestCheckExpression_Invalid(t *testing.T) {
	e := mockCELEvaluator(t)

	testCases := []struct {
		name       string
		expression string
	}{
		{"syntax error", "obj.metadata.name =="},
		{"unknown variable", "unknown.field > 0"},
		{"invalid function", "obj.metadata.name.unknownFunc()"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			expr := v1alpha1.Expression(tc.expression)
			err := e.CheckExpression(&expr)
			if err == nil {
				t.Errorf("CheckExpression(%q) expected error but got nil", tc.expression)
			}
		})
	}
}

func TestEvaluate_NilObjectMap(t *testing.T) {
	e := mockCELEvaluator(t)

	// nil objMap behaves like empty map for env vars
	expr := v1alpha1.Expression("true")
	result, err := e.Evaluate(expr, nil)
	if err != nil {
		t.Errorf("Evaluate with nil objMap returned error: %v", err)
	}
	if result.Value() != true {
		t.Errorf("Evaluate(true, nil) = %v, want true", result.Value())
	}
}

func TestEvaluate_ValidExpressions(t *testing.T) {
	e := mockCELEvaluator(t)

	testCases := []struct {
		name       string
		expression string
		objMap     map[string]interface{}
		wantType   string
		wantValue  interface{}
	}{
		{
			name:       "boolean literal true",
			expression: "true",
			objMap:     map[string]interface{}{},
			wantType:   "bool",
			wantValue:  true,
		},
		{
			name:       "boolean literal false",
			expression: "false",
			objMap:     map[string]interface{}{},
			wantType:   "bool",
			wantValue:  false,
		},
		{
			name:       "string literal",
			expression: "'hello'",
			objMap:     map[string]interface{}{},
			wantType:   "string",
			wantValue:  "hello",
		},
		{
			name:       "numeric literal int",
			expression: "42",
			objMap:     map[string]interface{}{},
			wantType:   "int",
			wantValue:  int64(42),
		},
		{
			name:       "numeric literal float",
			expression: "3.14",
			objMap:     map[string]interface{}{},
			wantType:   "double",
			wantValue:  3.14,
		},
		{
			name:       "obj field access",
			expression: "obj.metadata.name",
			objMap: map[string]interface{}{
				"obj": map[string]interface{}{
					"metadata": map[string]interface{}{
						"name": "nginx",
					},
				},
			},
			wantType:  "string",
			wantValue: "nginx",
		},
		{
			name:       "numeric comparison",
			expression: "obj.spec.replicas > 3",
			objMap: map[string]interface{}{
				"obj": map[string]interface{}{
					"spec": map[string]interface{}{
						"replicas": int64(5),
					},
				},
			},
			wantType:  "bool",
			wantValue: true,
		},
		{
			name:       "string comparison",
			expression: "obj.metadata.name == 'nginx'",
			objMap: map[string]interface{}{
				"obj": map[string]interface{}{
					"metadata": map[string]interface{}{
						"name": "nginx",
					},
				},
			},
			wantType:  "bool",
			wantValue: true,
		},
		{
			name:       "returned variable access",
			expression: "returned.status.readyReplicas",
			objMap: map[string]interface{}{
				"returned": map[string]interface{}{
					"status": map[string]interface{}{
						"readyReplicas": int64(3),
					},
				},
			},
			wantType:  "int",
			wantValue: int64(3),
		},
		{
			name:       "inventory variable access",
			expression: "inventory['key']",
			objMap: map[string]interface{}{
				"inventory": map[string]interface{}{
					"key": "value",
				},
			},
			wantType:  "string",
			wantValue: "value",
		},
		{
			name:       "propagation variable access",
			expression: "propagation.generation",
			objMap: map[string]interface{}{
				"propagation": map[string]interface{}{
					"generation": int64(10),
				},
			},
			wantType:  "int",
			wantValue: int64(10),
		},
		{
			name:       "map key access with brackets",
			expression: "obj.metadata.labels['app']",
			objMap: map[string]interface{}{
				"obj": map[string]interface{}{
					"metadata": map[string]interface{}{
						"labels": map[string]interface{}{
							"app": "nginx",
						},
					},
				},
			},
			wantType:  "string",
			wantValue: "nginx",
		},
		{
			name:       "in operator",
			expression: "'app' in obj.metadata.labels",
			objMap: map[string]interface{}{
				"obj": map[string]interface{}{
					"metadata": map[string]interface{}{
						"labels": map[string]interface{}{
							"app": "nginx",
						},
					},
				},
			},
			wantType:  "bool",
			wantValue: true,
		},
		{
			name:       "array access",
			expression: "obj.status.conditions[0].type",
			objMap: map[string]interface{}{
				"obj": map[string]interface{}{
					"status": map[string]interface{}{
						"conditions": []interface{}{
							map[string]interface{}{
								"type": "Ready",
							},
						},
					},
				},
			},
			wantType:  "string",
			wantValue: "Ready",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			expr := v1alpha1.Expression(tc.expression)
			result, err := e.Evaluate(expr, tc.objMap)
			if err != nil {
				t.Errorf("Evaluate(%q) returned error: %v", tc.expression, err)
				return
			}
			if result == nil {
				t.Error("Evaluate returned nil result")
				return
			}
			if result.Type().TypeName() != tc.wantType {
				t.Errorf("Evaluate(%q) type = %s, want %s", tc.expression, result.Type().TypeName(), tc.wantType)
			}
			if tc.wantValue != nil {
				val := result.Value()
				if val != tc.wantValue {
					t.Errorf("Evaluate(%q) value = %v, want %v", tc.expression, val, tc.wantValue)
				}
			}
		})
	}
}

func TestEvaluate_InvalidExpression(t *testing.T) {
	e := mockCELEvaluator(t)

	expr := v1alpha1.Expression("obj.unknown.field")
	objMap := map[string]interface{}{}
	_, err := e.Evaluate(expr, objMap)
	if err == nil {
		t.Error("Evaluate with invalid expression expected error but got nil")
	}
}

func TestEvaluate_TypeMismatch(t *testing.T) {
	e := mockCELEvaluator(t)

	// String + number should fail at check time
	expr := v1alpha1.Expression("obj.metadata.name + 5")
	objMap := map[string]interface{}{
		"obj": map[string]interface{}{
			"metadata": map[string]interface{}{
				"name": "nginx",
			},
		},
	}
	_, err := e.Evaluate(expr, objMap)
	if err == nil {
		t.Error("Evaluate with type mismatch expected error but got nil")
	}
}

func TestEvaluate_NilReturned(t *testing.T) {
	e := mockCELEvaluator(t)

	// Accessing a non-existent key errors at eval
	expr := v1alpha1.Expression("returned.status.nonexistent")
	objMap := map[string]interface{}{
		"returned": map[string]interface{}{
			"status": map[string]interface{}{
				"readyReplicas": int64(3),
			},
		},
	}
	_, err := e.Evaluate(expr, objMap)
	if err == nil {
		t.Error("Evaluate missing key expected error but got nil")
	}
}

func TestEvaluate_MissingVariables(t *testing.T) {
	e := mockCELEvaluator(t)

	// Missing returned variable - should error at eval
	expr := v1alpha1.Expression("returned.status.readyReplicas")
	_, err := e.Evaluate(expr, map[string]interface{}{})
	if err == nil {
		t.Errorf("Evaluate missing variable expected error but got nil")
	}
}

func TestEvaluate_ComplexExpression(t *testing.T) {
	e := mockCELEvaluator(t)

	// Test complex expression with multiple variables
	expr := v1alpha1.Expression("obj.spec.replicas == returned.status.readyReplicas && returned.status.readyReplicas > 0")
	objMap := map[string]interface{}{
		"obj": map[string]interface{}{
			"spec": map[string]interface{}{
				"replicas": int64(3),
			},
		},
		"returned": map[string]interface{}{
			"status": map[string]interface{}{
				"readyReplicas": int64(3),
			},
		},
	}
	result, err := e.Evaluate(expr, objMap)
	if err != nil {
		t.Errorf("Evaluate returned error: %v", err)
		return
	}
	if result == nil {
		t.Error("Evaluate returned nil result")
		return
	}
	if result.Type().TypeName() != "bool" {
		t.Errorf("Evaluate type = %s, want bool", result.Type().TypeName())
		return
	}
	val := result.Value()
	if val != true {
		t.Errorf("Evaluate value = %v, want true", val)
	}
}

func TestEvaluate_EmptyObjectMap(t *testing.T) {
	e := mockCELEvaluator(t)

	expr := v1alpha1.Expression("true")
	objMap := map[string]interface{}{}
	result, err := e.Evaluate(expr, objMap)
	if err != nil {
		t.Errorf("Evaluate returned error: %v", err)
	}
	if result == nil {
		t.Error("Evaluate returned nil result")
	}
	if result.Type().TypeName() != "bool" {
		t.Errorf("Evaluate type = %s, want bool", result.Type().TypeName())
	}
	val := result.Value()
	if val != true {
		t.Errorf("Evaluate value = %v, want true", val)
	}
}

func TestEvaluate_ResultImplementsRefVal(t *testing.T) {
	e := mockCELEvaluator(t)

	expr := v1alpha1.Expression("obj.metadata.name")
	objMap := map[string]interface{}{
		"obj": map[string]interface{}{
			"metadata": map[string]interface{}{
				"name": "nginx",
			},
		},
	}
	result, err := e.Evaluate(expr, objMap)
	if err != nil {
		t.Fatalf("Evaluate returned error: %v", err)
	}

	// Verify it implements ref.Val interface
	var _ ref.Val = result

	// Check methods exist
	_ = result.Type()
	_ = result.Value()
	_ = result.Equal(result)
}
