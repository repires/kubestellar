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

package status

import (
	"testing"

	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"k8s.io/utils/ptr"

	"github.com/kubestellar/kubestellar/api/control/v1alpha1"
)

func TestParseNumber(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    any
		wantErr bool
	}{
		{
			name:    "integer",
			input:   "42",
			want:    int64(42),
			wantErr: false,
		},
		{
			name:    "negative integer",
			input:   "-10",
			want:    int64(-10),
			wantErr: false,
		},
		{
			name:    "zero",
			input:   "0",
			want:    int64(0),
			wantErr: false,
		},
		{
			name:    "large positive integer",
			input:   "9223372036854775807",
			want:    int64(9223372036854775807),
			wantErr: false,
		},
		{
			name:    "large negative integer",
			input:   "-9223372036854775808",
			want:    int64(-9223372036854775808),
			wantErr: false,
		},
		{
			name:    "float",
			input:   "3.14",
			want:    3.14,
			wantErr: false,
		},
		{
			name:    "negative float",
			input:   "-2.5",
			want:    -2.5,
			wantErr: false,
		},
		{
			name:    "float with exponent",
			input:   "1e10",
			want:    1e10,
			wantErr: false,
		},
		{
			name:    "uint64 max",
			input:   "18446744073709551615",
			want:    uint64(18446744073709551615),
			wantErr: false,
		},
		{
			name:    "invalid string",
			input:   "abc",
			want:    nil,
			wantErr: true,
		},
		{
			name:    "empty string",
			input:   "",
			want:    nil,
			wantErr: true,
		},
		{
			name:    "mixed alphanumeric",
			input:   "123abc",
			want:    nil,
			wantErr: true,
		},
		{
			name:    "hex string",
			input:   "0xFF",
			want:    nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseNumber(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Errorf("parseNumber(%q) expected error, got nil", tt.input)
				}
				return
			}
			if err != nil {
				t.Errorf("parseNumber(%q) unexpected error: %v", tt.input, err)
				return
			}
			if got != tt.want {
				t.Errorf("parseNumber(%q) = %v (%T), want %v (%T)", tt.input, got, got, tt.want, tt.want)
			}
		})
	}
}

func TestNumericEqual(t *testing.T) {
	tests := []struct {
		name string
		a    interface{}
		b    interface{}
		want bool
	}{
		{
			name: "equal int64",
			a:    int64(42),
			b:    int64(42),
			want: true,
		},
		{
			name: "unequal int64",
			a:    int64(42),
			b:    int64(43),
			want: false,
		},
		{
			name: "equal uint64",
			a:    uint64(100),
			b:    uint64(100),
			want: true,
		},
		{
			name: "unequal uint64",
			a:    uint64(100),
			b:    uint64(101),
			want: false,
		},
		{
			name: "equal float64",
			a:    float64(3.14),
			b:    float64(3.14),
			want: true,
		},
		{
			name: "unequal float64",
			a:    float64(3.14),
			b:    float64(2.71),
			want: false,
		},
		{
			name: "different types int64 vs uint64",
			a:    int64(42),
			b:    uint64(42),
			want: false,
		},
		{
			name: "different types int64 vs float64",
			a:    int64(42),
			b:    float64(42.0),
			want: false,
		},
		{
			name: "different types uint64 vs float64",
			a:    uint64(42),
			b:    float64(42.0),
			want: false,
		},
		{
			name: "nil values",
			a:    nil,
			b:    nil,
			want: false,
		},
		{
			name: "string values",
			a:    "42",
			b:    "42",
			want: false,
		},
		{
			name: "int64 vs string",
			a:    int64(42),
			b:    "42",
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := numericEqual(tt.a, tt.b)
			if got != tt.want {
				t.Errorf("numericEqual(%v, %v) = %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestValidateValue(t *testing.T) {
	tests := []struct {
		name  string
		value *v1alpha1.Value
		want  bool
	}{
		{
			name:  "valid string",
			value: &v1alpha1.Value{Type: v1alpha1.TypeString, String: ptr.To("hello")},
			want:  true,
		},
		{
			name:  "invalid string - nil",
			value: &v1alpha1.Value{Type: v1alpha1.TypeString, String: nil},
			want:  false,
		},
		{
			name:  "valid number",
			value: &v1alpha1.Value{Type: v1alpha1.TypeNumber, Number: ptr.To("42")},
			want:  true,
		},
		{
			name:  "invalid number - nil",
			value: &v1alpha1.Value{Type: v1alpha1.TypeNumber, Number: nil},
			want:  false,
		},
		{
			name:  "valid bool",
			value: &v1alpha1.Value{Type: v1alpha1.TypeBool, Bool: ptr.To(true)},
			want:  true,
		},
		{
			name:  "invalid bool - nil",
			value: &v1alpha1.Value{Type: v1alpha1.TypeBool, Bool: nil},
			want:  false,
		},
		{
			name:  "valid object",
			value: &v1alpha1.Value{Type: v1alpha1.TypeObject, Object: &apiextensionsv1.JSON{Raw: []byte(`{"key":"value"}`)}},
			want:  true,
		},
		{
			name:  "invalid object - nil",
			value: &v1alpha1.Value{Type: v1alpha1.TypeObject, Object: nil},
			want:  false,
		},
		{
			name:  "valid null",
			value: &v1alpha1.Value{Type: v1alpha1.TypeNull},
			want:  true,
		},
		{
			name:  "invalid type",
			value: &v1alpha1.Value{Type: "InvalidType"},
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := validateValue(tt.value)
			if got != tt.want {
				t.Errorf("validateValue() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestValueEqual(t *testing.T) {
	tests := []struct {
		name string
		a    *v1alpha1.Value
		b    *v1alpha1.Value
		want bool
	}{
		{
			name: "equal strings",
			a:    &v1alpha1.Value{Type: v1alpha1.TypeString, String: ptr.To("hello")},
			b:    &v1alpha1.Value{Type: v1alpha1.TypeString, String: ptr.To("hello")},
			want: true,
		},
		{
			name: "unequal strings",
			a:    &v1alpha1.Value{Type: v1alpha1.TypeString, String: ptr.To("hello")},
			b:    &v1alpha1.Value{Type: v1alpha1.TypeString, String: ptr.To("world")},
			want: false,
		},
		{
			name: "equal numbers - int",
			a:    &v1alpha1.Value{Type: v1alpha1.TypeNumber, Number: ptr.To("42")},
			b:    &v1alpha1.Value{Type: v1alpha1.TypeNumber, Number: ptr.To("42")},
			want: true,
		},
		{
			name: "unequal numbers - int",
			a:    &v1alpha1.Value{Type: v1alpha1.TypeNumber, Number: ptr.To("42")},
			b:    &v1alpha1.Value{Type: v1alpha1.TypeNumber, Number: ptr.To("43")},
			want: false,
		},
		{
			name: "equal numbers - float",
			a:    &v1alpha1.Value{Type: v1alpha1.TypeNumber, Number: ptr.To("3.14")},
			b:    &v1alpha1.Value{Type: v1alpha1.TypeNumber, Number: ptr.To("3.14")},
			want: true,
		},
		{
			name: "unequal numbers - float",
			a:    &v1alpha1.Value{Type: v1alpha1.TypeNumber, Number: ptr.To("3.14")},
			b:    &v1alpha1.Value{Type: v1alpha1.TypeNumber, Number: ptr.To("2.71")},
			want: false,
		},
		{
			name: "equal bools",
			a:    &v1alpha1.Value{Type: v1alpha1.TypeBool, Bool: ptr.To(true)},
			b:    &v1alpha1.Value{Type: v1alpha1.TypeBool, Bool: ptr.To(true)},
			want: true,
		},
		{
			name: "unequal bools",
			a:    &v1alpha1.Value{Type: v1alpha1.TypeBool, Bool: ptr.To(true)},
			b:    &v1alpha1.Value{Type: v1alpha1.TypeBool, Bool: ptr.To(false)},
			want: false,
		},
		{
			name: "equal nulls",
			a:    &v1alpha1.Value{Type: v1alpha1.TypeNull},
			b:    &v1alpha1.Value{Type: v1alpha1.TypeNull},
			want: true,
		},
		{
			name: "different types",
			a:    &v1alpha1.Value{Type: v1alpha1.TypeString, String: ptr.To("42")},
			b:    &v1alpha1.Value{Type: v1alpha1.TypeNumber, Number: ptr.To("42")},
			want: false,
		},
		{
			name: "equal objects",
			a:    &v1alpha1.Value{Type: v1alpha1.TypeObject, Object: &apiextensionsv1.JSON{Raw: []byte(`{"key":"value"}`)}},
			b:    &v1alpha1.Value{Type: v1alpha1.TypeObject, Object: &apiextensionsv1.JSON{Raw: []byte(`{"key":"value"}`)}},
			want: true,
		},
		{
			name: "unequal objects",
			a:    &v1alpha1.Value{Type: v1alpha1.TypeObject, Object: &apiextensionsv1.JSON{Raw: []byte(`{"key":"value1"}`)}},
			b:    &v1alpha1.Value{Type: v1alpha1.TypeObject, Object: &apiextensionsv1.JSON{Raw: []byte(`{"key":"value2"}`)}},
			want: false,
		},
		{
			name: "invalid values - nil string",
			a:    &v1alpha1.Value{Type: v1alpha1.TypeString, String: nil},
			b:    &v1alpha1.Value{Type: v1alpha1.TypeString, String: ptr.To("hello")},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := valueEqual(tt.a, tt.b)
			if got != tt.want {
				t.Errorf("valueEqual() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStatusCombinationRowEqual(t *testing.T) {
	tests := []struct {
		name string
		a    *v1alpha1.StatusCombinationRow
		b    *v1alpha1.StatusCombinationRow
		want bool
	}{
		{
			name: "equal rows",
			a: &v1alpha1.StatusCombinationRow{
				Columns: []v1alpha1.Value{
					{Type: v1alpha1.TypeString, String: ptr.To("hello")},
					{Type: v1alpha1.TypeNumber, Number: ptr.To("42")},
				},
			},
			b: &v1alpha1.StatusCombinationRow{
				Columns: []v1alpha1.Value{
					{Type: v1alpha1.TypeString, String: ptr.To("hello")},
					{Type: v1alpha1.TypeNumber, Number: ptr.To("42")},
				},
			},
			want: true,
		},
		{
			name: "unequal rows - different values",
			a: &v1alpha1.StatusCombinationRow{
				Columns: []v1alpha1.Value{
					{Type: v1alpha1.TypeString, String: ptr.To("hello")},
				},
			},
			b: &v1alpha1.StatusCombinationRow{
				Columns: []v1alpha1.Value{
					{Type: v1alpha1.TypeString, String: ptr.To("world")},
				},
			},
			want: false,
		},
		{
			name: "unequal rows - different length",
			a: &v1alpha1.StatusCombinationRow{
				Columns: []v1alpha1.Value{
					{Type: v1alpha1.TypeString, String: ptr.To("hello")},
				},
			},
			b: &v1alpha1.StatusCombinationRow{
				Columns: []v1alpha1.Value{
					{Type: v1alpha1.TypeString, String: ptr.To("hello")},
					{Type: v1alpha1.TypeNumber, Number: ptr.To("42")},
				},
			},
			want: false,
		},
		{
			name: "empty rows",
			a:    &v1alpha1.StatusCombinationRow{Columns: []v1alpha1.Value{}},
			b:    &v1alpha1.StatusCombinationRow{Columns: []v1alpha1.Value{}},
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := statusCombinationRowEqual(tt.a, tt.b)
			if got != tt.want {
				t.Errorf("statusCombinationRowEqual() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStatusCombinationEqual(t *testing.T) {
	tests := []struct {
		name string
		a    *v1alpha1.NamedStatusCombination
		b    *v1alpha1.NamedStatusCombination
		want bool
	}{
		{
			name: "equal combinations",
			a: &v1alpha1.NamedStatusCombination{
				Name:        "test",
				ColumnNames: []string{"col1", "col2"},
				Rows: []v1alpha1.StatusCombinationRow{
					{Columns: []v1alpha1.Value{{Type: v1alpha1.TypeString, String: ptr.To("val1")}}},
				},
			},
			b: &v1alpha1.NamedStatusCombination{
				Name:        "test",
				ColumnNames: []string{"col1", "col2"},
				Rows: []v1alpha1.StatusCombinationRow{
					{Columns: []v1alpha1.Value{{Type: v1alpha1.TypeString, String: ptr.To("val1")}}},
				},
			},
			want: true,
		},
		{
			name: "different names",
			a: &v1alpha1.NamedStatusCombination{
				Name:        "test1",
				ColumnNames: []string{"col1"},
				Rows:        []v1alpha1.StatusCombinationRow{},
			},
			b: &v1alpha1.NamedStatusCombination{
				Name:        "test2",
				ColumnNames: []string{"col1"},
				Rows:        []v1alpha1.StatusCombinationRow{},
			},
			want: false,
		},
		{
			name: "different column names",
			a: &v1alpha1.NamedStatusCombination{
				Name:        "test",
				ColumnNames: []string{"col1", "col2"},
				Rows:        []v1alpha1.StatusCombinationRow{},
			},
			b: &v1alpha1.NamedStatusCombination{
				Name:        "test",
				ColumnNames: []string{"col1", "col3"},
				Rows:        []v1alpha1.StatusCombinationRow{},
			},
			want: false,
		},
		{
			name: "different column count",
			a: &v1alpha1.NamedStatusCombination{
				Name:        "test",
				ColumnNames: []string{"col1"},
				Rows:        []v1alpha1.StatusCombinationRow{},
			},
			b: &v1alpha1.NamedStatusCombination{
				Name:        "test",
				ColumnNames: []string{"col1", "col2"},
				Rows:        []v1alpha1.StatusCombinationRow{},
			},
			want: false,
		},
		{
			name: "different row count",
			a: &v1alpha1.NamedStatusCombination{
				Name:        "test",
				ColumnNames: []string{"col1"},
				Rows:        []v1alpha1.StatusCombinationRow{{Columns: []v1alpha1.Value{{Type: v1alpha1.TypeString, String: ptr.To("val1")}}}},
			},
			b: &v1alpha1.NamedStatusCombination{
				Name:        "test",
				ColumnNames: []string{"col1"},
				Rows:        []v1alpha1.StatusCombinationRow{},
			},
			want: false,
		},
		{
			name: "different row values",
			a: &v1alpha1.NamedStatusCombination{
				Name:        "test",
				ColumnNames: []string{"col1"},
				Rows: []v1alpha1.StatusCombinationRow{
					{Columns: []v1alpha1.Value{{Type: v1alpha1.TypeString, String: ptr.To("val1")}}},
				},
			},
			b: &v1alpha1.NamedStatusCombination{
				Name:        "test",
				ColumnNames: []string{"col1"},
				Rows: []v1alpha1.StatusCombinationRow{
					{Columns: []v1alpha1.Value{{Type: v1alpha1.TypeString, String: ptr.To("val2")}}},
				},
			},
			want: false,
		},
		{
			name: "rows in different order - should be equal",
			a: &v1alpha1.NamedStatusCombination{
				Name:        "test",
				ColumnNames: []string{"col1"},
				Rows: []v1alpha1.StatusCombinationRow{
					{Columns: []v1alpha1.Value{{Type: v1alpha1.TypeString, String: ptr.To("val1")}}},
					{Columns: []v1alpha1.Value{{Type: v1alpha1.TypeString, String: ptr.To("val2")}}},
				},
			},
			b: &v1alpha1.NamedStatusCombination{
				Name:        "test",
				ColumnNames: []string{"col1"},
				Rows: []v1alpha1.StatusCombinationRow{
					{Columns: []v1alpha1.Value{{Type: v1alpha1.TypeString, String: ptr.To("val2")}}},
					{Columns: []v1alpha1.Value{{Type: v1alpha1.TypeString, String: ptr.To("val1")}}},
				},
			},
			want: true,
		},
		{
			name: "empty combinations",
			a: &v1alpha1.NamedStatusCombination{
				Name:        "test",
				ColumnNames: []string{},
				Rows:        []v1alpha1.StatusCombinationRow{},
			},
			b: &v1alpha1.NamedStatusCombination{
				Name:        "test",
				ColumnNames: []string{},
				Rows:        []v1alpha1.StatusCombinationRow{},
			},
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := statusCombinationEqual(tt.a, tt.b)
			if got != tt.want {
				t.Errorf("statusCombinationEqual() = %v, want %v", got, tt.want)
			}
		})
	}
}
