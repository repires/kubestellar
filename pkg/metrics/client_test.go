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

package metrics

import (
	"errors"
	"fmt"
	"io"
	"testing"
	"time"

	k8serrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	k8smetrics "k8s.io/component-base/metrics"
)

func TestClientMetrics(t *testing.T) {
	reg := k8smetrics.NewKubeRegistry()
	msc := NewMultiSpaceClientMetrics()
	MustRegister(reg.Register, msc)
	cm := msc.MetricsForSpace("outer")
	cm.Record("widgets", "frob", nil, 42*time.Millisecond)
	gathered, err := reg.Gather()
	if err != nil {
		t.Error(err)
	}
	if len(gathered) != 1 {
		t.Fatalf("Got wrong number of MetricFamily: expected 1, got %d", len(gathered))
	}
}

var testGVR = schema.GroupVersionResource{Group: "apps", Version: "v1", Resource: "deployments"}

type testError struct{ msg string }

func (e *testError) Error() string { return e.msg }

func mustPanic(t *testing.T, fn func()) any {
	t.Helper()
	var recovered any
	func() {
		defer func() { recovered = recover() }()
		fn()
	}()
	if recovered == nil {
		t.Fatalf("expected panic, got none")
	}
	return recovered
}

func fakeAble() k8smetrics.Registerable {
	return k8smetrics.NewHistogramVec(&k8smetrics.HistogramOpts{
		Namespace: "test", Subsystem: "fake", Name: "histogram", Help: "fake histogram",
		StabilityLevel: k8smetrics.ALPHA, Buckets: []float64{0.1, 1},
	}, []string{"l"})
}

type failingRegisterable struct{ err error }

func (f *failingRegisterable) Register(RegisterFn) error { return f.err }

type latencySample struct {
	labels map[string]string
	count  uint64
}

func gatherLatency(t *testing.T, reg k8smetrics.KubeRegistry) []latencySample {
	t.Helper()
	families, err := reg.Gather()
	if err != nil {
		t.Fatalf("Gather: %v", err)
	}
	var out []latencySample
	for _, fam := range families {
		for _, m := range fam.GetMetric() {
			if m.GetHistogram() == nil {
				continue
			}
			labels := map[string]string{}
			for _, lp := range m.GetLabel() {
				labels[lp.GetName()] = lp.GetValue()
			}
			if _, ok := labels["method"]; !ok {
				continue
			}
			out = append(out, latencySample{labels: labels, count: m.GetHistogram().GetSampleCount()})
		}
	}
	return out
}

func findSample(samples []latencySample, want map[string]string) (latencySample, bool) {
	for _, s := range samples {
		match := true
		for k, v := range want {
			if s.labels[k] != v {
				match = false
				break
			}
		}
		if match {
			return s, true
		}
	}
	return latencySample{}, false
}

func TestGVRString(t *testing.T) {
	tests := []struct {
		name string
		gvr  schema.GroupVersionResource
		want string
	}{
		{name: "standard", gvr: schema.GroupVersionResource{Group: "apps", Version: "v1", Resource: "deployments"}, want: "deployments.v1.apps"},
		{name: "core group", gvr: schema.GroupVersionResource{Group: "", Version: "v1", Resource: "pods"}, want: "pods.v1."},
		{name: "CRD", gvr: schema.GroupVersionResource{Group: "controlplane.cluster.x-k8s.io", Version: "v1alpha1", Resource: "clusterviews"}, want: "clusterviews.v1alpha1.controlplane.cluster.x-k8s.io"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GVRString(tt.gvr); got != tt.want {
				t.Errorf("GVRString(%+v) = %q, want %q", tt.gvr, got, tt.want)
			}
		})
	}
}

func TestErrorShort(t *testing.T) {
	gr := schema.GroupResource{Group: "apps", Resource: "deployments"}
	generic := errors.New("boom")
	custom := &testError{msg: "custom"}
	wrappedEOF := fmt.Errorf("wrap: %w", io.EOF)
	tests := []struct {
		name string
		err  error
		want string
	}{
		{name: "nil", err: nil, want: ""},
		{name: "not found", err: k8serrors.NewNotFound(gr, "foo"), want: "apiStatus:NotFound"},
		{name: "already exists", err: k8serrors.NewAlreadyExists(gr, "foo"), want: "apiStatus:AlreadyExists"},
		{name: "conflict", err: k8serrors.NewConflict(gr, "foo", errors.New("conflict")), want: "apiStatus:Conflict"},
		{name: "unauthorized", err: k8serrors.NewUnauthorized("nope"), want: "apiStatus:Unauthorized"},
		{name: "empty reason", err: &k8serrors.StatusError{ErrStatus: metav1.Status{}}, want: "apiStatus:"},
		{name: "panic sentinel", err: errPanic, want: "panic"},
		{name: "io.EOF", err: io.EOF, want: "io.EOF"},
		{name: "io.ErrClosedPipe", err: io.ErrClosedPipe, want: "io.ErrClosedPipe"},
		{name: "io.ErrUnexpectedEOF", err: io.ErrUnexpectedEOF, want: "io.ErrUnexpectedEOF"},
		{name: "generic", err: generic, want: fmt.Sprintf("%T", generic)},
		{name: "custom type", err: custom, want: fmt.Sprintf("%T", custom)},
		{name: "wrapped EOF not unwrapped", err: wrappedEOF, want: fmt.Sprintf("%T", wrappedEOF)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ErrorShort(tt.err); got != tt.want {
				t.Errorf("ErrorShort(%v) = %q, want %q", tt.err, got, tt.want)
			}
		})
	}
}

func TestMust(t *testing.T) {
	Must(nil)
	sentinel := errors.New("boom")
	if got := mustPanic(t, func() { Must(sentinel) }); got != error(sentinel) {
		t.Errorf("panic value = %v, want %v", got, sentinel)
	}
}

func TestMustRegister(t *testing.T) {
	sentinel := errors.New("register failed")
	MustRegister(func(r k8smetrics.Registerable) error { return nil }, &failingRegisterable{})
	if got := mustPanic(t, func() {
		MustRegister(func(r k8smetrics.Registerable) error { return sentinel }, &failingRegisterable{err: sentinel})
	}); got != error(sentinel) {
		t.Errorf("panic value = %v, want %v", got, sentinel)
	}
}

func TestMustRegisterAbles(t *testing.T) {
	sentinel := errors.New("register failed")
	regFn := func(r k8smetrics.Registerable) error { return sentinel }
	if got := mustPanic(t, func() { MustRegisterAbles(regFn, fakeAble()) }); got != error(sentinel) {
		t.Errorf("panic value = %v, want %v", got, sentinel)
	}
	calls := 0
	okReg := func(r k8smetrics.Registerable) error { calls++; return nil }
	MustRegisterAbles(okReg, fakeAble(), fakeAble())
	if calls != 2 {
		t.Errorf("RegisterFn called %d times, want 2", calls)
	}
}

func TestMultiSpaceClientMetricsRegister(t *testing.T) {
	msc := NewMultiSpaceClientMetrics()
	var got k8smetrics.Registerable
	if err := msc.Register(func(r k8smetrics.Registerable) error { got = r; return nil }); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if got == nil {
		t.Fatal("Register forwarded nil")
	}
	sentinel := errors.New("nope")
	if err := msc.Register(func(r k8smetrics.Registerable) error { return sentinel }); !errors.Is(err, sentinel) {
		t.Errorf("Register error = %v, want %v", err, sentinel)
	}
}

func TestMetricsForSpaceIsolation(t *testing.T) {
	msc := NewMultiSpaceClientMetrics()
	reg := k8smetrics.NewKubeRegistry()
	MustRegister(reg.Register, msc)
	outer := msc.MetricsForSpace("outer")
	inner := msc.MetricsForSpace("inner")
	if outer == nil || inner == nil {
		t.Fatal("MetricsForSpace returned nil")
	}
	if outer == inner {
		t.Error("MetricsForSpace returned same client for different spaces")
	}
}

func TestEndToEndMetricsPipeline(t *testing.T) {
	reg := k8smetrics.NewKubeRegistry()
	msc := NewMultiSpaceClientMetrics()
	MustRegister(reg.Register, msc)
	resource := GVRString(testGVR)
	gr := schema.GroupResource{Group: "apps", Resource: "deployments"}
	genericErr := errors.New("boom")

	msc.SpaceRecord("outer", resource, "get", nil, 10*time.Millisecond)
	msc.MetricsForSpace("inner").Record(resource, "delete", genericErr, 20*time.Millisecond)
	msc.MetricsForSpace("outer").ResourceMetrics(testGVR).ResourceRecord("list", nil, 30*time.Millisecond)
	msc.MetricsForSpace("outer").ResourceMetrics(testGVR).ResourceRecord("watch", io.EOF, 40*time.Millisecond)
	msc.SpaceRecord("outer", resource, "create", errPanic, 50*time.Millisecond)
	msc.MetricsForSpace("inner").Record(resource, "update", k8serrors.NewNotFound(gr, "foo"), 60*time.Millisecond)

	samples := gatherLatency(t, reg)
	cases := []struct {
		name   string
		labels map[string]string
	}{
		{name: "SpaceRecord success", labels: map[string]string{"space": "outer", "resource": resource, "method": "get", "error": ""}},
		{name: "Record generic error", labels: map[string]string{"space": "inner", "resource": resource, "method": "delete", "error": fmt.Sprintf("%T", genericErr)}},
		{name: "ResourceRecord success", labels: map[string]string{"space": "outer", "resource": resource, "method": "list", "error": ""}},
		{name: "ResourceRecord io error", labels: map[string]string{"space": "outer", "resource": resource, "method": "watch", "error": "io.EOF"}},
		{name: "SpaceRecord panic", labels: map[string]string{"space": "outer", "resource": resource, "method": "create", "error": "panic"}},
		{name: "Record NotFound", labels: map[string]string{"space": "inner", "resource": resource, "method": "update", "error": "apiStatus:NotFound"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, ok := findSample(samples, tc.labels)
			if !ok {
				t.Fatalf("no series with labels %v in %v", tc.labels, samples)
			}
			if s.count != 1 {
				t.Errorf("series %v count = %d, want 1", tc.labels, s.count)
			}
		})
	}
}
