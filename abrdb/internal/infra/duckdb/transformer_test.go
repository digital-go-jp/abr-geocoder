package duckdb

import (
	"strings"
	"testing"

	"github.com/digital-go-jp/abr-geocoder/common/duck"
)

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

// TestConvertFullWidthNumbers runs the generated expression in DuckDB.
// The expected values come from Unicode, where U+FF01-U+FF5E are U+0021-U+007E
// shifted by 0xFEE0, not from the tables the expression embeds.
func TestConvertFullWidthNumbers(t *testing.T) {
	var fullWidth, halfWidth strings.Builder
	for r := rune('!'); r <= '~'; r++ {
		halfWidth.WriteRune(r)
		fullWidth.WriteRune(r + 0xFEE0)
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "every full-width ASCII character", input: fullWidth.String(), want: halfWidth.String()},
		{name: "underscore", input: "大字萩＿", want: "大字萩_"},
		{name: "square brackets", input: "中立売通［烏丸西入］", want: "中立売通[烏丸西入]"},
		{name: "wave dash and digits", input: "字国見（２３～２９８番地）", want: "字国見(23~298番地)"},
		{name: "no full-width characters", input: "旭ケ丘1丁目", want: "旭ケ丘1丁目"},
	}

	d, err := duck.Open("")
	if err != nil {
		t.Fatalf("open duckdb: %v", err)
	}
	defer func() { _ = d.Close() }()
	query := "SELECT " + convertFullWidthNumbers("v") + " FROM (SELECT ?::VARCHAR AS v)"

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got string
			if err := d.QueryRowContext(t.Context(), query, tt.input).Scan(&got); err != nil {
				t.Fatalf("query: %v", err)
			}
			if got != tt.want {
				t.Errorf("convertFullWidthNumbers(%q) = %q, want %q", tt.input, got, tt.want)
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
