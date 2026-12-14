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

package status

import (
	"testing"

	"github.com/kubestellar/kubestellar/api/control/v1alpha1"
)

func exprPtr(s string) *v1alpha1.Expression {
	e := v1alpha1.Expression(s)
	return &e
}

func TestCELEvaluatorCheckExpression(t *testing.T) {
	evaluator, err := newCELEvaluator()
	if err != nil {
		t.Fatalf("newCELEvaluator() error = %v", err)
	}

	tests := []struct {
		name       string
		expression *v1alpha1.Expression
		wantErr    bool
	}{
		{name: "nil expression", expression: nil, wantErr: false},
		{name: "valid expression", expression: exprPtr(`obj["ready"] == true`), wantErr: false},
		{name: "parse error", expression: exprPtr(`obj[`), wantErr: true},
		{name: "unknown variable", expression: exprPtr(`nope == true`), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := evaluator.CheckExpression(tt.expression)
			if tt.wantErr && err == nil {
				t.Error("CheckExpression() error = nil, want error")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("CheckExpression() error = %v, want nil", err)
			}
		})
	}
}

func TestCELEvaluatorEvaluate(t *testing.T) {
	evaluator, err := newCELEvaluator()
	if err != nil {
		t.Fatalf("newCELEvaluator() error = %v", err)
	}

	baseVars := func(ready bool) map[string]interface{} {
		return map[string]interface{}{
			sourceObjectKey:    map[string]interface{}{"ready": ready},
			returnedKey:        map[string]interface{}{},
			inventoryKey:       map[string]string{},
			propagationMetaKey: map[string]interface{}{},
		}
	}

	tests := []struct {
		name       string
		expression v1alpha1.Expression
		vars       map[string]interface{}
		want       interface{}
		wantErr    bool
	}{
		{
			name:       "ready is true",
			expression: v1alpha1.Expression(`obj["ready"] == true`),
			vars:       baseVars(true),
			want:       true,
		},
		{
			name:       "ready is false",
			expression: v1alpha1.Expression(`obj["ready"] == true`),
			vars:       baseVars(false),
			want:       false,
		},
		{
			name:       "invalid expression",
			expression: v1alpha1.Expression(`obj[`),
			vars:       baseVars(true),
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := evaluator.Evaluate(tt.expression, tt.vars)
			if tt.wantErr {
				if err == nil {
					t.Error("Evaluate() error = nil, want error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Evaluate() error = %v, want nil", err)
			}
			if got := result.Value(); got != tt.want {
				t.Errorf("Evaluate() = %v, want %v", got, tt.want)
			}
		})
	}
}
