/*
Copyright 2025 The KubeStellar Authors.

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

package binding

import (
	"testing"

	"github.com/go-logr/logr/testr"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
)

func TestLabelsMatchAny(t *testing.T) {
	logger := testr.New(t)

	tests := []struct {
		name      string
		labelSet  map[string]string
		selectors []metav1.LabelSelector
		wantMatch bool
	}{
		{
			name:      "empty label set, empty selectors",
			labelSet:  map[string]string{},
			selectors: []metav1.LabelSelector{},
			wantMatch: false,
		},
		{
			name:      "empty label set, non-empty selector",
			labelSet:  map[string]string{},
			selectors: []metav1.LabelSelector{{MatchLabels: map[string]string{"app": "test"}}},
			wantMatch: false,
		},
		{
			name:      "matching label with MatchLabels",
			labelSet:  map[string]string{"app": "test", "env": "prod"},
			selectors: []metav1.LabelSelector{{MatchLabels: map[string]string{"app": "test"}}},
			wantMatch: true,
		},
		{
			name:      "non-matching label with MatchLabels",
			labelSet:  map[string]string{"app": "test", "env": "prod"},
			selectors: []metav1.LabelSelector{{MatchLabels: map[string]string{"app": "other"}}},
			wantMatch: false,
		},
		{
			name:      "multiple selectors, first matches",
			labelSet:  map[string]string{"app": "test", "env": "prod"},
			selectors: []metav1.LabelSelector{{MatchLabels: map[string]string{"app": "test"}}, {MatchLabels: map[string]string{"app": "other"}}},
			wantMatch: true,
		},
		{
			name:      "multiple selectors, second matches",
			labelSet:  map[string]string{"app": "test", "env": "prod"},
			selectors: []metav1.LabelSelector{{MatchLabels: map[string]string{"app": "other"}}, {MatchLabels: map[string]string{"env": "prod"}}},
			wantMatch: true,
		},
		{
			name:      "multiple selectors, none match",
			labelSet:  map[string]string{"app": "test", "env": "prod"},
			selectors: []metav1.LabelSelector{{MatchLabels: map[string]string{"app": "other"}}, {MatchLabels: map[string]string{"env": "dev"}}},
			wantMatch: false,
		},
		{
			name:      "MatchExpressions - In operator matches",
			labelSet:  map[string]string{"app": "test", "env": "prod"},
			selectors: []metav1.LabelSelector{{MatchExpressions: []metav1.LabelSelectorRequirement{{Key: "env", Operator: metav1.LabelSelectorOpIn, Values: []string{"prod", "dev"}}}}},
			wantMatch: true,
		},
		{
			name:      "MatchExpressions - In operator does not match",
			labelSet:  map[string]string{"app": "test", "env": "staging"},
			selectors: []metav1.LabelSelector{{MatchExpressions: []metav1.LabelSelectorRequirement{{Key: "env", Operator: metav1.LabelSelectorOpIn, Values: []string{"prod", "dev"}}}}},
			wantMatch: false,
		},
		{
			name:      "MatchExpressions - NotIn operator matches",
			labelSet:  map[string]string{"app": "test", "env": "staging"},
			selectors: []metav1.LabelSelector{{MatchExpressions: []metav1.LabelSelectorRequirement{{Key: "env", Operator: metav1.LabelSelectorOpNotIn, Values: []string{"prod", "dev"}}}}},
			wantMatch: true,
		},
		{
			name:      "MatchExpressions - Exists operator matches",
			labelSet:  map[string]string{"app": "test", "env": "prod"},
			selectors: []metav1.LabelSelector{{MatchExpressions: []metav1.LabelSelectorRequirement{{Key: "env", Operator: metav1.LabelSelectorOpExists}}}},
			wantMatch: true,
		},
		{
			name:      "MatchExpressions - DoesNotExist operator matches",
			labelSet:  map[string]string{"app": "test"},
			selectors: []metav1.LabelSelector{{MatchExpressions: []metav1.LabelSelectorRequirement{{Key: "env", Operator: metav1.LabelSelectorOpDoesNotExist}}}},
			wantMatch: true,
		},
		{
			name:      "MatchExpressions - DoesNotExist operator does not match",
			labelSet:  map[string]string{"app": "test", "env": "prod"},
			selectors: []metav1.LabelSelector{{MatchExpressions: []metav1.LabelSelectorRequirement{{Key: "env", Operator: metav1.LabelSelectorOpDoesNotExist}}}},
			wantMatch: false,
		},
		{
			name:      "combined MatchLabels and MatchExpressions",
			labelSet:  map[string]string{"app": "test", "env": "prod", "tier": "frontend"},
			selectors: []metav1.LabelSelector{{MatchLabels: map[string]string{"app": "test"}, MatchExpressions: []metav1.LabelSelectorRequirement{{Key: "env", Operator: metav1.LabelSelectorOpIn, Values: []string{"prod"}}}}},
			wantMatch: true,
		},
		{
			name:      "invalid selector handled gracefully",
			labelSet:  map[string]string{"app": "test"},
			selectors: []metav1.LabelSelector{{MatchExpressions: []metav1.LabelSelectorRequirement{{Key: "env", Operator: "InvalidOperator", Values: []string{"prod"}}}}},
			wantMatch: false,
		},
		{
			name:      "label set with labels.Set",
			labelSet:  labels.Set{"app": "test", "env": "prod"},
			selectors: []metav1.LabelSelector{{MatchLabels: map[string]string{"app": "test"}}},
			wantMatch: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := labelsMatchAny(logger, tt.labelSet, tt.selectors)
			if got != tt.wantMatch {
				t.Errorf("labelsMatchAny() = %v, want %v", got, tt.wantMatch)
			}
		})
	}
}

func TestALabelSelectorIsEmpty(t *testing.T) {
	tests := []struct {
		name      string
		selectors []metav1.LabelSelector
		wantEmpty bool
	}{
		{
			name:      "no selectors",
			selectors: []metav1.LabelSelector{},
			wantEmpty: false,
		},
		{
			name:      "single empty selector",
			selectors: []metav1.LabelSelector{{}},
			wantEmpty: true,
		},
		{
			name:      "multiple empty selectors",
			selectors: []metav1.LabelSelector{{}, {}},
			wantEmpty: true,
		},
		{
			name:      "one empty, one non-empty selector",
			selectors: []metav1.LabelSelector{{}, {MatchLabels: map[string]string{"app": "test"}}},
			wantEmpty: true,
		},
		{
			name:      "MatchLabels present",
			selectors: []metav1.LabelSelector{{MatchLabels: map[string]string{"app": "test"}}},
			wantEmpty: false,
		},
		{
			name:      "MatchExpressions present",
			selectors: []metav1.LabelSelector{{MatchExpressions: []metav1.LabelSelectorRequirement{{Key: "env", Operator: metav1.LabelSelectorOpIn, Values: []string{"prod"}}}}},
			wantEmpty: false,
		},
		{
			name:      "empty MatchLabels map",
			selectors: []metav1.LabelSelector{{MatchLabels: map[string]string{}}},
			wantEmpty: true,
		},
		{
			name:      "empty MatchExpressions slice",
			selectors: []metav1.LabelSelector{{MatchExpressions: []metav1.LabelSelectorRequirement{}}},
			wantEmpty: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ALabelSelectorIsEmpty(tt.selectors...)
			if got != tt.wantEmpty {
				t.Errorf("ALabelSelectorIsEmpty() = %v, want %v", got, tt.wantEmpty)
			}
		})
	}
}
