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

package aggregation

import (
	"math"
	"testing"
)

func TestGetMin(t *testing.T) {
	tests := []struct {
		name     string
		statuses []map[string]interface{}
		field    string
		want     int64
	}{
		{
			name:     "empty statuses",
			statuses: []map[string]interface{}{},
			field:    "replicas",
			want:     0,
		},
		{
			name:     "no matching field",
			statuses: []map[string]interface{}{{"other": int64(5)}},
			field:    "replicas",
			want:     0,
		},
		{
			name:     "single value",
			statuses: []map[string]interface{}{{"replicas": int64(3)}},
			field:    "replicas",
			want:     3,
		},
		{
			name:     "multiple values",
			statuses: []map[string]interface{}{
				{"replicas": int64(5)},
				{"replicas": int64(2)},
				{"replicas": int64(8)},
			},
			field: "replicas",
			want:  2,
		},
		{
			name:     "negative values",
			statuses: []map[string]interface{}{
				{"replicas": int64(-5)},
				{"replicas": int64(-2)},
				{"replicas": int64(8)},
			},
			field: "replicas",
			want:  -5,
		},
		{
			name:     "mixed types - only int64 considered",
			statuses: []map[string]interface{}{
				{"replicas": int64(5)},
				{"replicas": "2"},
				{"replicas": int64(8)},
				{"replicas": 2.0},
			},
			field: "replicas",
			want:  5,
		},
		{
			name:     "all same values",
			statuses: []map[string]interface{}{
				{"replicas": int64(3)},
				{"replicas": int64(3)},
				{"replicas": int64(3)},
			},
			field: "replicas",
			want:  3,
		},
		{
			name:     "MaxInt64 value",
			statuses: []map[string]interface{}{
				{"replicas": int64(math.MaxInt64)},
				{"replicas": int64(5)},
			},
			field: "replicas",
			want:  5,
		},
		{
			name:     "MinInt64 value",
			statuses: []map[string]interface{}{
				{"replicas": int64(math.MinInt64)},
				{"replicas": int64(5)},
			},
			field: "replicas",
			want:  math.MinInt64,
		},
		{
			name:     "some entries missing field",
			statuses: []map[string]interface{}{
				{"replicas": int64(10)},
				{"other": int64(1)},
				{"replicas": int64(5)},
			},
			field: "replicas",
			want:  5,
		},
		{
			name:     "zero value",
			statuses: []map[string]interface{}{
				{"replicas": int64(0)},
				{"replicas": int64(5)},
			},
			field: "replicas",
			want:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetMin(tt.statuses, tt.field)
			if got != tt.want {
				t.Errorf("GetMin() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetMax(t *testing.T) {
	tests := []struct {
		name     string
		statuses []map[string]interface{}
		field    string
		want     int64
	}{
		{
			name:     "empty statuses",
			statuses: []map[string]interface{}{},
			field:    "replicas",
			want:     0,
		},
		{
			name:     "no matching field",
			statuses: []map[string]interface{}{{"other": int64(5)}},
			field:    "replicas",
			want:     0,
		},
		{
			name:     "single value",
			statuses: []map[string]interface{}{{"replicas": int64(3)}},
			field:    "replicas",
			want:     3,
		},
		{
			name:     "multiple values",
			statuses: []map[string]interface{}{
				{"replicas": int64(5)},
				{"replicas": int64(2)},
				{"replicas": int64(8)},
			},
			field: "replicas",
			want:  8,
		},
		{
			name:     "negative values",
			statuses: []map[string]interface{}{
				{"replicas": int64(-5)},
				{"replicas": int64(-2)},
				{"replicas": int64(8)},
			},
			field: "replicas",
			want:  8,
		},
		{
			name:     "mixed types - only int64 considered",
			statuses: []map[string]interface{}{
				{"replicas": int64(5)},
				{"replicas": "10"},
				{"replicas": int64(8)},
				{"replicas": 15.0},
			},
			field: "replicas",
			want:  8,
		},
		{
			name:     "all same values",
			statuses: []map[string]interface{}{
				{"replicas": int64(3)},
				{"replicas": int64(3)},
				{"replicas": int64(3)},
			},
			field: "replicas",
			want:  3,
		},
		{
			name:     "MaxInt64 value",
			statuses: []map[string]interface{}{
				{"replicas": int64(math.MaxInt64)},
				{"replicas": int64(5)},
			},
			field: "replicas",
			want:  math.MaxInt64,
		},
		{
			name:     "MinInt64 value",
			statuses: []map[string]interface{}{
				{"replicas": int64(math.MinInt64)},
				{"replicas": int64(5)},
			},
			field: "replicas",
			want:  5,
		},
		{
			name:     "some entries missing field",
			statuses: []map[string]interface{}{
				{"replicas": int64(10)},
				{"other": int64(100)},
				{"replicas": int64(5)},
			},
			field: "replicas",
			want:  10,
		},
		{
			name:     "zero value",
			statuses: []map[string]interface{}{
				{"replicas": int64(0)},
				{"replicas": int64(5)},
			},
			field: "replicas",
			want:  5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetMax(tt.statuses, tt.field)
			if got != tt.want {
				t.Errorf("GetMax() = %v, want %v", got, tt.want)
			}
		})
	}
}