package matching

import (
	"slices"
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/cache"
)

func TestChiwariForms(t *testing.T) {
	tests := []struct {
		name     string
		addr     string
		wantHead string
		want     []koazaForm
	}{
		{"number before a hyphen", "岩手県九戸郡軽米町大字晴山23-35", "岩手県九戸郡軽米町大字晴山", []koazaForm{{"岩手県九戸郡軽米町大字晴山第23地割35", "第23地割"}, {"岩手県九戸郡軽米町大字晴山23地割35", "23地割"}}},
		{"building after a space is kept", "岩手県花巻市栃内1-5 A棟", "岩手県花巻市栃内", []koazaForm{{"岩手県花巻市栃内第1地割5 A棟", "第1地割"}, {"岩手県花巻市栃内1地割5 A棟", "1地割"}}},
		{"only the first number becomes a chiwari", "岩手県八幡平市大更35-62-1", "岩手県八幡平市大更", []koazaForm{{"岩手県八幡平市大更第35地割62-1", "第35地割"}, {"岩手県八幡平市大更35地割62-1", "35地割"}}},
		{"chiwari written with 第", "岩手県和賀郡西和賀町沢内字太田第2地割81-1", "岩手県和賀郡西和賀町沢内字太田", []koazaForm{{"岩手県和賀郡西和賀町沢内字太田2地割81-1", "2地割"}}},
		{"chiwari written without 第", "岩手県花巻市石鳥谷町北寺林11地割107-1", "岩手県花巻市石鳥谷町北寺林", []koazaForm{{"岩手県花巻市石鳥谷町北寺林第11地割107-1", "第11地割"}}},
		{"chiwari written before a hyphenated lot", "岩手県花巻市高木第16地割68-6 A-1", "岩手県花巻市高木", []koazaForm{{"岩手県花巻市高木16地割68-6 A-1", "16地割"}}},
		{"single number", "岩手県九戸郡軽米町大字晴山23", "", nil},
		{"hyphen in the building name only", "岩手県盛岡市内丸 B-2", "", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			head, got := chiwariForms(tt.addr)
			if head != tt.wantHead || !slices.Equal(got, tt.want) {
				t.Errorf("chiwariForms(%q) = %q, %q, want %q, %q", tt.addr, head, got, tt.wantHead, tt.want)
			}
		})
	}
}

func TestRecordedChiwari(t *testing.T) {
	oazas := []cache.ChiwariOaza{
		{Name: "飯岡", WithDai: false},
		{Name: "上飯岡", WithDai: true},
		{Name: "大ガ生", WithDai: false},
		{Name: "晴山", WithDai: true},
		{Name: "混在", WithDai: true},
		{Name: "混在", WithDai: false},
	}
	tests := []struct {
		name        string
		head        string
		wantWithDai bool
		wantPlain   bool
	}{
		{name: "oaza with 第", head: "岩手県九戸郡軽米町大字晴山", wantWithDai: true},
		{name: "longest oaza is taken", head: "岩手県盛岡市上飯岡", wantWithDai: true},
		{name: "shorter oaza alone", head: "岩手県盛岡市下飯岡", wantPlain: true},
		{name: "spelling folded as in the cache", head: "岩手県盛岡市大ヶ生", wantPlain: true},
		{name: "oaza recorded in both forms", head: "岩手県盛岡市混在", wantWithDai: true, wantPlain: true},
		{name: "oaza without 地割", head: "岩手県盛岡市内丸"},
		{name: "no oaza in the city", head: "岩手県盛岡市晴山町"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			withDai, plain := recordedChiwari(oazas, tt.head)
			if withDai != tt.wantWithDai || plain != tt.wantPlain {
				t.Errorf("recordedChiwari(%q) = %v, %v, want %v, %v", tt.head, withDai, plain, tt.wantWithDai, tt.wantPlain)
			}
		})
	}
}
