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

package binding

import (
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestALabelSelectorIsEmpty(t *testing.T) {
	nonEmptyByLabels := metav1.LabelSelector{MatchLabels: map[string]string{"app": "web"}}
	nonEmptyByExpressions := metav1.LabelSelector{MatchExpressions: []metav1.LabelSelectorRequirement{
		{Key: "app", Operator: metav1.LabelSelectorOpExists},
	}}

	tests := []struct {
		name      string
		selectors []metav1.LabelSelector
		want      bool
	}{
		{name: "no selectors", selectors: nil, want: false},
		{name: "single empty selector", selectors: []metav1.LabelSelector{{}}, want: true},
		{name: "match labels", selectors: []metav1.LabelSelector{nonEmptyByLabels}, want: false},
		{name: "match expressions", selectors: []metav1.LabelSelector{nonEmptyByExpressions}, want: false},
		{name: "empty among non-empty", selectors: []metav1.LabelSelector{nonEmptyByLabels, {}}, want: true},
		{name: "all non-empty", selectors: []metav1.LabelSelector{nonEmptyByLabels, nonEmptyByExpressions}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ALabelSelectorIsEmpty(tt.selectors...); got != tt.want {
				t.Errorf("ALabelSelectorIsEmpty() = %v, want %v", got, tt.want)
			}
		})
	}
}
