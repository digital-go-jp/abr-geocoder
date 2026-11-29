package repository

import (
	"slices"
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

func TestFilterBasicByPref(t *testing.T) {
	rows := func() []BasicResult {
		return []BasicResult{{LgCode: "011002"}, {LgCode: "131016"}, {LgCode: "132012"}}
	}
	tests := []struct {
		pref string
		want []string
	}{
		{"", []string{"011002", "131016", "132012"}},
		{model.All, []string{"011002", "131016", "132012"}},
		{"13", []string{"131016", "132012"}},
		{"1", []string{"011002"}},
		{"01", []string{"011002"}},
		{"14", nil},
		{" 13", []string{"131016", "132012"}},
	}
	for _, tt := range tests {
		t.Run("pref "+tt.pref, func(t *testing.T) {
			var got []string
			for _, r := range filterBasicByPref(rows(), tt.pref) {
				got = append(got, r.LgCode)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("filterBasicByPref(%q) = %v, want %v", tt.pref, got, tt.want)
			}
		})
	}
}

func TestOrderBasicResults(t *testing.T) {
	flg := func(s string) *string { return &s }
	row := func(name string, parcels, rsdtdsps int, machiazaID, lgCode string, f *string) BasicResult {
		return BasicResult{NormalizedAddress: name, ParcelCount: parcels, RsdtdspCount: rsdtdsps, MachiazaID: machiazaID, LgCode: lgCode, RsdtAddrFlg: f}
	}
	tests := []struct {
		name  string
		rows  []BasicResult
		limit int
		want  []string
	}{
		{
			name:  "parcel and rsdtdsp count descending",
			rows:  []BasicResult{row("few", 1, 0, "0001000", "131016", flg("0")), row("many", 1, 5, "0001000", "131016", nil)},
			limit: 5,
			want:  []string{"many", "few"},
		},
		{
			name:  "machiaza_id descending",
			rows:  []BasicResult{row("low", 1, 0, "0001000", "131016", nil), row("high", 1, 0, "0002000", "131016", nil)},
			limit: 5,
			want:  []string{"high", "low"},
		},
		{
			name:  "lg_code ascending",
			rows:  []BasicResult{row("later", 1, 0, "0001000", "132012", nil), row("earlier", 1, 0, "0001000", "131016", nil)},
			limit: 5,
			want:  []string{"earlier", "later"},
		},
		{
			name:  "rsdt_addr_flg ascending with null last",
			rows:  []BasicResult{row("null", 1, 0, "0001000", "131016", nil), row("one", 1, 0, "0001000", "131016", flg("1")), row("zero", 1, 0, "0001000", "131016", flg("0"))},
			limit: 5,
			want:  []string{"zero", "one", "null"},
		},
		{
			name:  "limit",
			rows:  []BasicResult{row("b", 1, 0, "0001000", "131016", nil), row("a", 2, 0, "0001000", "131016", nil)},
			limit: 1,
			want:  []string{"a"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			for _, r := range orderBasicResults(tt.rows, tt.limit) {
				got = append(got, r.NormalizedAddress)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("orderBasicResults() = %v, want %v", got, tt.want)
			}
		})
	}
}
