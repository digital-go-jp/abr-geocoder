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

// The cache stores the names as ABR writes them.
// A row keeps that form in ABRNames and gives the matcher the narrowed form.
func TestFindBasicByAddress_NarrowsNames(t *testing.T) {
	repo := newFixtureRepo(t)
	ctx := t.Context()
	if _, err := repo.db.ExecContext(ctx, `INSERT INTO cache_machiaza
		(pref_code, lg_code, machiaza_id, rsdt_addr_flg, pref, county, city, ward,
		 kyoto_st, oaza_cho, chome, koaza, machiaza_dist, wake_num_flg,
		 normalized_address, has_chome, parcel_count, rsdtdsp_count, lon, lat)
		VALUES (1, '011011', '0013002', 1, '北海道', NULL, '札幌市', '中央区',
		 NULL, '北１条西', '２丁目', NULL, NULL, 0,
		 '札幌市中央区北1条西2@', TRUE, 0, 0, NULL, NULL)`); err != nil {
		t.Fatalf("insert fixture: %v", err)
	}

	results, err := repo.FindBasicByAddress(ctx, BasicSearchParams{Address: "札幌市中央区北1条西2@", PrefCode: "01", Limit: 1})
	if err != nil {
		t.Fatalf("FindBasicByAddress() error = %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("len(results) = %d, want 1", len(results))
	}
	br := results[0]
	if got := strVal(br.OazaCho); got != "北1条西" {
		t.Errorf("OazaCho = %q, want 北1条西", got)
	}
	if got := strVal(br.Chome); got != "2丁目" {
		t.Errorf("Chome = %q, want 2丁目", got)
	}
	if got := strVal(br.ABRNames.OazaCho); got != "北１条西" {
		t.Errorf("ABRNames.OazaCho = %q, want 北１条西", got)
	}
	if got := strVal(br.ABRNames.Chome); got != "２丁目" {
		t.Errorf("ABRNames.Chome = %q, want ２丁目", got)
	}
	if got := BasicResultToNormalized(&br).Machiaza.Names; strVal(got.Chome) != "２丁目" {
		t.Errorf("Machiaza.Names.Chome = %q, want ２丁目", strVal(got.Chome))
	}
}

func TestMachiazaRow(t *testing.T) {
	repo := newFixtureRepo(t)
	ctx := t.Context()
	if _, err := repo.db.ExecContext(ctx, `INSERT INTO cache_machiaza
		(pref_code, lg_code, machiaza_id, rsdt_addr_flg, pref, city, ward, oaza_cho, chome,
		 wake_num_flg, normalized_address, has_chome, parcel_count, rsdtdsp_count)
		VALUES (14, '141046', '0144000', 0, '神奈川県', '横浜市', '中区', '弁天通', NULL,
		 0, '横浜市中区弁天通', TRUE, 119, 0),
		(14, '141046', '0144003', 0, '神奈川県', '横浜市', '中区', '弁天通', '３丁目',
		 0, '横浜市中区弁天通3丁目', TRUE, 0, 0),
		(14, '141046', '0144004', 0, '神奈川県', '横浜市', '中区', '弁天通', '４丁目',
		 0, '横浜市中区弁天通4丁目', TRUE, 7, 0),
		(14, '141046', '0144004', 1, '神奈川県', '横浜市', '中区', '弁天通', '４丁目',
		 0, '横浜市中区弁天通4丁目', TRUE, 7, 3)`); err != nil {
		t.Fatalf("insert fixture: %v", err)
	}

	tests := []struct {
		name               string
		lgCode, machiazaID string
		want               *MachiazaRow
	}{
		{name: "a machiaza holding lots", lgCode: "141046", machiazaID: "0144000", want: &MachiazaRow{ParcelCount: 119, RsdtAddrFlg: new("0")}},
		{name: "a machiaza holding none", lgCode: "141046", machiazaID: "0144003", want: &MachiazaRow{RsdtAddrFlg: new("0")}},
		{name: "a machiaza with rows of either flag", lgCode: "141046", machiazaID: "0144004", want: &MachiazaRow{ParcelCount: 7}},
		{name: "no such machiaza", lgCode: "141046", machiazaID: "0144009", want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := repo.MachiazaRow(ctx, tt.lgCode, tt.machiazaID)
			if err != nil {
				t.Fatalf("MachiazaRow() error = %v", err)
			}
			if (got == nil) != (tt.want == nil) {
				t.Fatalf("MachiazaRow() = %v, want %v", got, tt.want)
			}
			if got == nil {
				return
			}
			if got.ParcelCount != tt.want.ParcelCount || strVal(got.RsdtAddrFlg) != strVal(tt.want.RsdtAddrFlg) {
				t.Errorf("MachiazaRow() = {%d %q}, want {%d %q}", got.ParcelCount, strVal(got.RsdtAddrFlg), tt.want.ParcelCount, strVal(tt.want.RsdtAddrFlg))
			}
		})
	}
}

func TestChomeName(t *testing.T) {
	repo := newFixtureRepo(t)
	ctx := t.Context()
	if _, err := repo.db.ExecContext(ctx, `INSERT INTO cache_machiaza
		(pref_code, lg_code, machiaza_id, rsdt_addr_flg, pref, county, city, ward,
		 kyoto_st, oaza_cho, chome, koaza, machiaza_dist, wake_num_flg,
		 normalized_address, has_chome, parcel_count, rsdtdsp_count, lon, lat)
		VALUES (27, '271420', '0004003', 1, '大阪府', NULL, '堺市', '中区',
		 NULL, '深阪', '３丁', NULL, NULL, 0,
		 '堺市中区深阪3丁', TRUE, 0, 774, NULL, NULL)`); err != nil {
		t.Fatalf("insert fixture: %v", err)
	}

	tests := []struct {
		name               string
		lgCode, machiazaID string
		want               *string
	}{
		{name: "the ABR form of the chome", lgCode: "271420", machiazaID: "0004003", want: new("３丁")},
		{name: "a machiaza without a chome", lgCode: "131016", machiazaID: "0001000", want: nil},
		{name: "no such machiaza", lgCode: "271420", machiazaID: "0004009", want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := repo.ChomeName(ctx, tt.lgCode, tt.machiazaID)
			if err != nil {
				t.Fatalf("ChomeName() error = %v", err)
			}
			if (got == nil) != (tt.want == nil) || (got != nil && *got != *tt.want) {
				t.Errorf("ChomeName() = %q, want %q", strVal(got), strVal(tt.want))
			}
		})
	}
}
