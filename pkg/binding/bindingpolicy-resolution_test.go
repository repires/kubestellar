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
	"reflect"
	"testing"

	"k8s.io/apimachinery/pkg/util/sets"

	"github.com/kubestellar/kubestellar/api/control/v1alpha1"
)

func TestDownsyncModulationZeroEqualAndExternalRoundTrip(t *testing.T) {
	zero := ZeroDownsyncModulation()
	if !zero.Equal(zero) {
		t.Error("ZeroDownsyncModulation should equal itself")
	}
	if got := zero.ToExternal(); !reflect.DeepEqual(got, v1alpha1.DownsyncModulation{StatusCollectors: []string{}}) &&
		!reflect.DeepEqual(got, v1alpha1.DownsyncModulation{}) {
		t.Errorf("zero ToExternal() = %+v, want empty modulation", got)
	}

	external := v1alpha1.DownsyncModulation{
		CreateOnly:                 true,
		StatusCollectors:           []string{"b-collector", "a-collector"},
		WantSingletonReportedState: true,
	}
	mod := DownsyncModulationFromExternal(external)
	if got := mod.ToExternal(); !reflect.DeepEqual(got.CreateOnly, external.CreateOnly) ||
		!reflect.DeepEqual(got.WantSingletonReportedState, external.WantSingletonReportedState) ||
		!reflect.DeepEqual(got.WantMultiWECReportedState, external.WantMultiWECReportedState) ||
		!reflect.DeepEqual(got.StatusCollectors, []string{"a-collector", "b-collector"}) {
		t.Errorf("ToExternal(FromExternal()) = %+v, want round-trip with sorted collectors", got)
	}
}

func TestDownsyncModulationEqualDifferences(t *testing.T) {
	base := DownsyncModulationFromExternal(v1alpha1.DownsyncModulation{
		StatusCollectors: []string{"c1"},
	})

	tests := []struct {
		name   string
		mutate func(*DownsyncModulation)
		want   bool
	}{
		{name: "identical", mutate: func(*DownsyncModulation) {}, want: true},
		{name: "create only differs", mutate: func(d *DownsyncModulation) { d.CreateOnly = true }, want: false},
		{name: "singleton differs", mutate: func(d *DownsyncModulation) { d.WantSingletonReportedState = true }, want: false},
		{name: "multi-WEC differs", mutate: func(d *DownsyncModulation) { d.WantMultiWECReportedState = true }, want: false},
		{name: "collector added differs", mutate: func(d *DownsyncModulation) { d.StatusCollectors.Insert("c2") }, want: false},
		{name: "collector removed differs", mutate: func(d *DownsyncModulation) { d.StatusCollectors.Delete("c1") }, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			other := base
			other.StatusCollectors = sets.New(base.StatusCollectors.UnsortedList()...)
			tt.mutate(&other)
			if got := base.Equal(other); got != tt.want {
				t.Errorf("Equal() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDownsyncModulationAddExternalIsMonotonicUnion(t *testing.T) {
	mod := DownsyncModulationFromExternal(v1alpha1.DownsyncModulation{
		StatusCollectors: []string{"c1"},
	})

	mod.AddExternal(v1alpha1.DownsyncModulation{
		CreateOnly:                true,
		StatusCollectors:          []string{"c1", "c2"},
		WantMultiWECReportedState: true,
	})
	// Adding an all-false external modulation must not clear set bits or collectors.
	mod.AddExternal(v1alpha1.DownsyncModulation{})

	want := DownsyncModulationFromExternal(v1alpha1.DownsyncModulation{
		CreateOnly:                true,
		StatusCollectors:          []string{"c1", "c2"},
		WantMultiWECReportedState: true,
	})
	if !mod.Equal(want) {
		t.Errorf("AddExternal() = %+v, want %+v", mod, want)
	}
}

func TestDestinationsMatch(t *testing.T) {
	tests := []struct {
		name     string
		resolved sets.Set[string]
		binding  []v1alpha1.Destination
		want     bool
	}{
		{name: "both empty", resolved: sets.New[string](), binding: nil, want: true},
		{
			name:     "exact match regardless of order",
			resolved: sets.New("cluster-a", "cluster-b"),
			binding:  []v1alpha1.Destination{{ClusterId: "cluster-b"}, {ClusterId: "cluster-a"}},
			want:     true,
		},
		{
			name:     "missing destination",
			resolved: sets.New("cluster-a"),
			binding:  []v1alpha1.Destination{{ClusterId: "cluster-a"}, {ClusterId: "cluster-b"}},
			want:     false,
		},
		{
			name:     "extra resolved destination",
			resolved: sets.New("cluster-a", "cluster-b"),
			binding:  []v1alpha1.Destination{{ClusterId: "cluster-a"}},
			want:     false,
		},
		{
			name:     "same length different cluster",
			resolved: sets.New("cluster-a"),
			binding:  []v1alpha1.Destination{{ClusterId: "cluster-b"}},
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := destinationsMatch(tt.resolved, tt.binding); got != tt.want {
				t.Errorf("destinationsMatch() = %v, want %v", got, tt.want)
			}
		})
	}
}
