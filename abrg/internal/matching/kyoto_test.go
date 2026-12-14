package matching

import (
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

func TestBuildSearchAddrWithoutKyotoSt(t *testing.T) {

	tests := []struct {
		name       string
		sa         *model.StructuredAddress
		afterColon string
		want       string
	}{
		// Real data from DuckDB cache_machiaza (kyoto_st patterns)
		{
			name: "上長者町通千本東入愛染寺町",
			sa: &model.StructuredAddress{
				City:    new("京都市"),
				Ward:    new("上京区"),
				KyotoSt: new("上長者町通千本東入"),
				OazaCho: new("愛染寺町"),
			},
			afterColon: "123",
			want:       "京都市上京区愛染寺町:123",
		},
		{
			name: "大宮通元誓願寺下ル石薬師町",
			sa: &model.StructuredAddress{
				City:    new("京都市"),
				Ward:    new("上京区"),
				KyotoSt: new("大宮通元誓願寺下る"),
				OazaCho: new("石薬師町"),
			},
			afterColon: "",
			want:       "京都市上京区石薬師町",
		},
		{
			name: "七本松通中立売下る一番町",
			sa: &model.StructuredAddress{
				City:    new("京都市"),
				Ward:    new("上京区"),
				KyotoSt: new("七本松通中立売下る"),
				OazaCho: new("一番町"),
			},
			afterColon: "45",
			want:       "京都市上京区一番町:45",
		},
		{
			name: "大宮通丸太町上る一町目",
			sa: &model.StructuredAddress{
				City:    new("京都市"),
				Ward:    new("上京区"),
				KyotoSt: new("大宮通丸太町上る"),
				OazaCho: new("一町目"),
			},
			afterColon: "",
			want:       "京都市上京区一町目",
		},
		{
			name: "non-kyoto address",
			sa: &model.StructuredAddress{
				City:    new("大阪市"),
				Ward:    new("中央区"),
				OazaCho: new("難波"),
				Chome:   new("1丁目"),
			},
			afterColon: "1-1",
			want:       "大阪市中央区難波1丁目:1-1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := buildSearchAddrWithoutKyotoSt(tt.sa, tt.afterColon)
			if got != tt.want {
				t.Errorf("buildSearchAddrWithoutKyotoSt() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNamesAnotherTown(t *testing.T) {
	result := func(oazaCho, chome *string) model.MatchedResult {
		return model.MatchedResult{StructuredAddress: model.StructuredAddress{OazaCho: oazaCho, Chome: chome}}
	}

	tests := []struct {
		name    string
		results []model.MatchedResult
		town    model.MatchedResult
		want    bool
	}{
		{"another town", []model.MatchedResult{result(new("岡松町"), nil)}, result(new("亀屋町"), nil), true},
		{"same town", []model.MatchedResult{result(new("亀屋町"), nil)}, result(new("亀屋町"), nil), false},
		{"chome inside the town name", []model.MatchedResult{result(new("笹屋町三丁目"), nil)}, result(new("笹屋町"), new("三丁目")), false},
		{"chome inside the town name in another numeral", []model.MatchedResult{result(new("笹屋町三丁目"), nil)}, result(new("笹屋町"), new("3丁目")), false},
		{"same town with and without a chome", []model.MatchedResult{result(new("笹屋町"), nil)}, result(new("笹屋町"), new("三丁目")), false},
		{"towns whose names differ by a variant character", []model.MatchedResult{result(new("船屋町"), nil)}, result(new("舟屋町"), nil), true},
		{"chome inside the town name in full-width digits", []model.MatchedResult{result(new("笹屋町３丁目"), nil)}, result(new("笹屋町"), new("三丁目")), false},
		{"another town with the same chome", []model.MatchedResult{result(new("松屋町"), new("三丁目"))}, result(new("笹屋町"), new("三丁目")), true},
		{"no results", nil, result(new("亀屋町"), nil), false},
		{"result without a town", []model.MatchedResult{result(nil, nil)}, result(new("亀屋町"), nil), false},
		{"written town without a name", []model.MatchedResult{result(new("岡松町"), nil)}, result(nil, nil), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := namesAnotherTown(tt.results, &tt.town); got != tt.want {
				t.Errorf("namesAnotherTown() = %v, want %v", got, tt.want)
			}
		})
	}
}
