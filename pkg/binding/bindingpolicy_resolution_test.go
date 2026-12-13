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

	"k8s.io/apimachinery/pkg/util/sets"
	"k8s.io/utils/ptr"

	"github.com/kubestellar/kubestellar/api/control/v1alpha1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestDestinationsMatch(t *testing.T) {
	tests := []struct {
		name                 string
		resolvedDestinations sets.Set[string]
		bindingDestinations  []v1alpha1.Destination
		wantMatch            bool
	}{
		{
			name:                 "both empty",
			resolvedDestinations: sets.New[string](),
			bindingDestinations:  []v1alpha1.Destination{},
			wantMatch:            true,
		},
		{
			name:                 "resolved empty, binding not",
			resolvedDestinations: sets.New[string](),
			bindingDestinations:  []v1alpha1.Destination{{ClusterId: "cluster1"}},
			wantMatch:            false,
		},
		{
			name:                 "binding empty, resolved not",
			resolvedDestinations: sets.New[string]("cluster1"),
			bindingDestinations:  []v1alpha1.Destination{},
			wantMatch:            false,
		},
		{
			name:                 "single matching destination",
			resolvedDestinations: sets.New[string]("cluster1"),
			bindingDestinations:  []v1alpha1.Destination{{ClusterId: "cluster1"}},
			wantMatch:            true,
		},
		{
			name:                 "single non-matching destination",
			resolvedDestinations: sets.New[string]("cluster1"),
			bindingDestinations:  []v1alpha1.Destination{{ClusterId: "cluster2"}},
			wantMatch:            false,
		},
		{
			name:                 "multiple matching destinations",
			resolvedDestinations: sets.New[string]("cluster1", "cluster2", "cluster3"),
			bindingDestinations:  []v1alpha1.Destination{{ClusterId: "cluster1"}, {ClusterId: "cluster2"}, {ClusterId: "cluster3"}},
			wantMatch:            true,
		},
		{
			name:                 "multiple destinations, one missing",
			resolvedDestinations: sets.New[string]("cluster1", "cluster2"),
			bindingDestinations:  []v1alpha1.Destination{{ClusterId: "cluster1"}, {ClusterId: "cluster2"}, {ClusterId: "cluster3"}},
			wantMatch:            false,
		},
		{
			name:                 "multiple destinations, extra in resolved",
			resolvedDestinations: sets.New[string]("cluster1", "cluster2", "cluster3"),
			bindingDestinations:  []v1alpha1.Destination{{ClusterId: "cluster1"}, {ClusterId: "cluster2"}},
			wantMatch:            false,
		},
		{
			name:                 "duplicate binding destinations with same cluster",
			resolvedDestinations: sets.New[string]("cluster1"),
			bindingDestinations:  []v1alpha1.Destination{{ClusterId: "cluster1"}, {ClusterId: "cluster1"}},
			wantMatch:            false,
		},
		{
			name:                 "destinations with different ClusterId field",
			resolvedDestinations: sets.New[string]("cluster-a"),
			bindingDestinations:  []v1alpha1.Destination{{ClusterId: "cluster-a"}},
			wantMatch:            true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := destinationsMatch(tt.resolvedDestinations, tt.bindingDestinations)
			if got != tt.wantMatch {
				t.Errorf("destinationsMatch() = %v, want %v", got, tt.wantMatch)
			}
		})
	}
}

func TestDestinationsStringSetToSortedDestinations(t *testing.T) {
	tests := []struct {
		name     string
		input    sets.Set[string]
		expected []v1alpha1.Destination
	}{
		{
			name:     "empty set",
			input:    sets.New[string](),
			expected: []v1alpha1.Destination{},
		},
		{
			name:     "single element",
			input:    sets.New[string]("cluster1"),
			expected: []v1alpha1.Destination{{ClusterId: "cluster1"}},
		},
		{
			name:     "multiple elements",
			input:    sets.New[string]("cluster1", "cluster2", "cluster3"),
			expected: []v1alpha1.Destination{{ClusterId: "cluster1"}, {ClusterId: "cluster2"}, {ClusterId: "cluster3"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := destinationsStringSetToSortedDestinations(tt.input)

			if len(result) != len(tt.expected) {
				t.Errorf("destinationsStringSetToSortedDestinations() length = %d, want %d", len(result), len(tt.expected))
				return
			}

			// Convert to sets for comparison since order may vary
			resultSet := sets.New[string]()
			for _, d := range result {
				resultSet.Insert(d.ClusterId)
			}
			expectedSet := sets.New[string]()
			for _, d := range tt.expected {
				expectedSet.Insert(d.ClusterId)
			}

			if !resultSet.Equal(expectedSet) {
				t.Errorf("destinationsStringSetToSortedDestinations() = %v, want %v", resultSet.UnsortedList(), expectedSet.UnsortedList())
			}
		})
	}
}

func TestSortBindingWorkloadObjects(t *testing.T) {
	tests := []struct {
		name     string
		input    *v1alpha1.DownsyncObjectClauses
		expected *v1alpha1.DownsyncObjectClauses
	}{
		{
			name: "empty workload",
			input: &v1alpha1.DownsyncObjectClauses{
				ClusterScope:   []v1alpha1.ClusterScopeDownsyncClause{},
				NamespaceScope: []v1alpha1.NamespaceScopeDownsyncClause{},
			},
			expected: &v1alpha1.DownsyncObjectClauses{
				ClusterScope:   []v1alpha1.ClusterScopeDownsyncClause{},
				NamespaceScope: []v1alpha1.NamespaceScopeDownsyncClause{},
			},
		},
		{
			name: "unsorted cluster scope",
			input: &v1alpha1.DownsyncObjectClauses{
				ClusterScope: []v1alpha1.ClusterScopeDownsyncClause{
					{ClusterScopeDownsyncObject: v1alpha1.ClusterScopeDownsyncObject{GroupVersionResource: metav1.GroupVersionResource{Group: "", Version: "v1", Resource: "configmaps"}, Name: "cm-b", ResourceVersion: "2"}},
					{ClusterScopeDownsyncObject: v1alpha1.ClusterScopeDownsyncObject{GroupVersionResource: metav1.GroupVersionResource{Group: "", Version: "v1", Resource: "configmaps"}, Name: "cm-a", ResourceVersion: "1"}},
					{ClusterScopeDownsyncObject: v1alpha1.ClusterScopeDownsyncObject{GroupVersionResource: metav1.GroupVersionResource{Group: "apps", Version: "v1", Resource: "deployments"}, Name: "deploy-a", ResourceVersion: "3"}},
				},
				NamespaceScope: []v1alpha1.NamespaceScopeDownsyncClause{},
			},
			expected: &v1alpha1.DownsyncObjectClauses{
				ClusterScope: []v1alpha1.ClusterScopeDownsyncClause{
					{ClusterScopeDownsyncObject: v1alpha1.ClusterScopeDownsyncObject{GroupVersionResource: metav1.GroupVersionResource{Group: "", Version: "v1", Resource: "configmaps"}, Name: "cm-a", ResourceVersion: "1"}},
					{ClusterScopeDownsyncObject: v1alpha1.ClusterScopeDownsyncObject{GroupVersionResource: metav1.GroupVersionResource{Group: "", Version: "v1", Resource: "configmaps"}, Name: "cm-b", ResourceVersion: "2"}},
					{ClusterScopeDownsyncObject: v1alpha1.ClusterScopeDownsyncObject{GroupVersionResource: metav1.GroupVersionResource{Group: "apps", Version: "v1", Resource: "deployments"}, Name: "deploy-a", ResourceVersion: "3"}},
				},
				NamespaceScope: []v1alpha1.NamespaceScopeDownsyncClause{},
			},
		},
		{
			name: "unsorted namespace scope",
			input: &v1alpha1.DownsyncObjectClauses{
				ClusterScope: []v1alpha1.ClusterScopeDownsyncClause{},
				NamespaceScope: []v1alpha1.NamespaceScopeDownsyncClause{
					{NamespaceScopeDownsyncObject: v1alpha1.NamespaceScopeDownsyncObject{GroupVersionResource: metav1.GroupVersionResource{Group: "", Version: "v1", Resource: "services"}, Namespace: "ns-b", Name: "svc-b", ResourceVersion: "2"}},
					{NamespaceScopeDownsyncObject: v1alpha1.NamespaceScopeDownsyncObject{GroupVersionResource: metav1.GroupVersionResource{Group: "", Version: "v1", Resource: "services"}, Namespace: "ns-a", Name: "svc-a", ResourceVersion: "1"}},
					{NamespaceScopeDownsyncObject: v1alpha1.NamespaceScopeDownsyncObject{GroupVersionResource: metav1.GroupVersionResource{Group: "apps", Version: "v1", Resource: "statefulsets"}, Namespace: "ns-a", Name: "sts-a", ResourceVersion: "3"}},
				},
			},
			expected: &v1alpha1.DownsyncObjectClauses{
				ClusterScope: []v1alpha1.ClusterScopeDownsyncClause{},
				NamespaceScope: []v1alpha1.NamespaceScopeDownsyncClause{
					{NamespaceScopeDownsyncObject: v1alpha1.NamespaceScopeDownsyncObject{GroupVersionResource: metav1.GroupVersionResource{Group: "", Version: "v1", Resource: "services"}, Namespace: "ns-a", Name: "svc-a", ResourceVersion: "1"}},
					{NamespaceScopeDownsyncObject: v1alpha1.NamespaceScopeDownsyncObject{GroupVersionResource: metav1.GroupVersionResource{Group: "", Version: "v1", Resource: "services"}, Namespace: "ns-b", Name: "svc-b", ResourceVersion: "2"}},
					{NamespaceScopeDownsyncObject: v1alpha1.NamespaceScopeDownsyncObject{GroupVersionResource: metav1.GroupVersionResource{Group: "apps", Version: "v1", Resource: "statefulsets"}, Namespace: "ns-a", Name: "sts-a", ResourceVersion: "3"}},
				},
			},
		},
		{
			name: "mixed scope",
			input: &v1alpha1.DownsyncObjectClauses{
				ClusterScope: []v1alpha1.ClusterScopeDownsyncClause{
					{ClusterScopeDownsyncObject: v1alpha1.ClusterScopeDownsyncObject{GroupVersionResource: metav1.GroupVersionResource{Group: "", Version: "v1", Resource: "namespaces"}, Name: "ns-b", ResourceVersion: "2"}},
					{ClusterScopeDownsyncObject: v1alpha1.ClusterScopeDownsyncObject{GroupVersionResource: metav1.GroupVersionResource{Group: "", Version: "v1", Resource: "namespaces"}, Name: "ns-a", ResourceVersion: "1"}},
				},
				NamespaceScope: []v1alpha1.NamespaceScopeDownsyncClause{
					{NamespaceScopeDownsyncObject: v1alpha1.NamespaceScopeDownsyncObject{GroupVersionResource: metav1.GroupVersionResource{Group: "", Version: "v1", Resource: "pods"}, Namespace: "ns-a", Name: "pod-b", ResourceVersion: "2"}},
					{NamespaceScopeDownsyncObject: v1alpha1.NamespaceScopeDownsyncObject{GroupVersionResource: metav1.GroupVersionResource{Group: "", Version: "v1", Resource: "pods"}, Namespace: "ns-a", Name: "pod-a", ResourceVersion: "1"}},
				},
			},
			expected: &v1alpha1.DownsyncObjectClauses{
				ClusterScope: []v1alpha1.ClusterScopeDownsyncClause{
					{ClusterScopeDownsyncObject: v1alpha1.ClusterScopeDownsyncObject{GroupVersionResource: metav1.GroupVersionResource{Group: "", Version: "v1", Resource: "namespaces"}, Name: "ns-a", ResourceVersion: "1"}},
					{ClusterScopeDownsyncObject: v1alpha1.ClusterScopeDownsyncObject{GroupVersionResource: metav1.GroupVersionResource{Group: "", Version: "v1", Resource: "namespaces"}, Name: "ns-b", ResourceVersion: "2"}},
				},
				NamespaceScope: []v1alpha1.NamespaceScopeDownsyncClause{
					{NamespaceScopeDownsyncObject: v1alpha1.NamespaceScopeDownsyncObject{GroupVersionResource: metav1.GroupVersionResource{Group: "", Version: "v1", Resource: "pods"}, Namespace: "ns-a", Name: "pod-a", ResourceVersion: "1"}},
					{NamespaceScopeDownsyncObject: v1alpha1.NamespaceScopeDownsyncObject{GroupVersionResource: metav1.GroupVersionResource{Group: "", Version: "v1", Resource: "pods"}, Namespace: "ns-a", Name: "pod-b", ResourceVersion: "2"}},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Deep copy input to avoid mutation
			input := &v1alpha1.DownsyncObjectClauses{
				ClusterScope:   make([]v1alpha1.ClusterScopeDownsyncClause, len(tt.input.ClusterScope)),
				NamespaceScope: make([]v1alpha1.NamespaceScopeDownsyncClause, len(tt.input.NamespaceScope)),
			}
			copy(input.ClusterScope, tt.input.ClusterScope)
			copy(input.NamespaceScope, tt.input.NamespaceScope)

			sortBindingWorkloadObjects(input)

			// Compare ClusterScope
			if len(input.ClusterScope) != len(tt.expected.ClusterScope) {
				t.Errorf("ClusterScope length = %d, want %d", len(input.ClusterScope), len(tt.expected.ClusterScope))
			} else {
				for i := range input.ClusterScope {
					if input.ClusterScope[i].GroupVersionResource != tt.expected.ClusterScope[i].GroupVersionResource ||
						input.ClusterScope[i].Name != tt.expected.ClusterScope[i].Name ||
						input.ClusterScope[i].ResourceVersion != tt.expected.ClusterScope[i].ResourceVersion {
						t.Errorf("ClusterScope[%d] = %+v, want %+v", i, input.ClusterScope[i], tt.expected.ClusterScope[i])
					}
				}
			}

			// Compare NamespaceScope
			if len(input.NamespaceScope) != len(tt.expected.NamespaceScope) {
				t.Errorf("NamespaceScope length = %d, want %d", len(input.NamespaceScope), len(tt.expected.NamespaceScope))
			} else {
				for i := range input.NamespaceScope {
					if input.NamespaceScope[i].GroupVersionResource != tt.expected.NamespaceScope[i].GroupVersionResource ||
						input.NamespaceScope[i].Namespace != tt.expected.NamespaceScope[i].Namespace ||
						input.NamespaceScope[i].Name != tt.expected.NamespaceScope[i].Name ||
						input.NamespaceScope[i].ResourceVersion != tt.expected.NamespaceScope[i].ResourceVersion {
						t.Errorf("NamespaceScope[%d] = %+v, want %+v", i, input.NamespaceScope[i], tt.expected.NamespaceScope[i])
					}
				}
			}
		})
	}
}

// ptrToString is a helper to create a *string from a string literal
func ptrToString(s string) *string {
	return ptr.To(s)
}
