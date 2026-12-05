package duckdb

import "testing"

func TestAlias(t *testing.T) {
	tests := []struct {
		name     string
		hasPos   bool
		column   string
		expected string
	}{
		{
			name:     "with position data",
			hasPos:   true,
			column:   "lg_code",
			expected: "t.lg_code",
		},
		{
			name:     "without position data",
			hasPos:   false,
			column:   "lg_code",
			expected: "lg_code",
		},
		{
			name:     "with position - complex column",
			hasPos:   true,
			column:   "oaza_cho",
			expected: "t.oaza_cho",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := alias(tt.hasPos, tt.column)
			if got != tt.expected {
				t.Errorf("alias(%v, %q) = %q, want %q", tt.hasPos, tt.column, got, tt.expected)
			}
		})
	}
}

func TestColumnSpecSQL(t *testing.T) {
	tests := []struct {
		name     string
		spec     columnSpec
		expected string
	}{
		{
			name: "expression with alias",
			spec: columnSpec{
				expr:  "CAST(col AS INT)",
				alias: "col_int",
			},
			expected: "CAST(col AS INT) as col_int",
		},
		{
			name: "simple column with empty alias",
			spec: columnSpec{
				expr:  "lg_code",
				alias: "",
			},
			expected: "lg_code as ",
		},
		{
			name: "aliased column reference",
			spec: columnSpec{
				expr:  "t.lg_code",
				alias: "lg_code",
			},
			expected: "t.lg_code as lg_code",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.spec.sql()
			if got != tt.expected {
				t.Errorf("columnSpec.sql() = %q, want %q", got, tt.expected)
			}
		})
	}
}
