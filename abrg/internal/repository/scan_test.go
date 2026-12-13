package repository

import (
	"database/sql"
	"testing"
)

func TestPadID(t *testing.T) {
	tests := []struct {
		name  string
		id    sql.Null[int64]
		width int
		want  sql.Null[string]
	}{
		{"lg_code with a leading zero", sql.Null[int64]{V: 11002, Valid: true}, 6, sql.Null[string]{V: "011002", Valid: true}},
		{"full width", sql.Null[int64]{V: 131016, Valid: true}, 6, sql.Null[string]{V: "131016", Valid: true}},
		{"NULL", sql.Null[int64]{}, 3, sql.Null[string]{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := padID(tt.id, tt.width); got != tt.want {
				t.Errorf("padID(%v, %d) = %v, want %v", tt.id, tt.width, got, tt.want)
			}
		})
	}
}

func TestIDArg(t *testing.T) {
	tests := []struct {
		id   string
		want any
	}{
		{"011002", 11002},
		{"0002001", 2001},
		{"", nil},
		{"13101X", nil},
	}
	for _, tt := range tests {
		if got := idArg(tt.id); got != tt.want {
			t.Errorf("idArg(%q) = %v, want %v", tt.id, got, tt.want)
		}
	}
}
