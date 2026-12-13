package issues

import (
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// TestIssue499 covers Kyoto addresses that name a town the ward has several of, under streets ABR does not pair it with.
// Such an address stops at the ward when the fuzzy search would answer a town it does not name.
// Issue #499: 京都市の同じ区に同名の町が複数あると、通り名との組み合わせが ABR に無い住所が別の町に一致する
// https://github.com/digital-go-jp/abr-geocoder/issues/499
func TestIssue499(t *testing.T) {
	query := func(address string) model.MatchQuery {
		return model.MatchQuery{Address: address, Category: model.CategoryAll, Pref: "all", Limit: 1}
	}

	runNormalizeTests(t, []normalizeTestCase{
		{
			// 上京区 has four towns named 亀屋町 (lg_code=261025 machiaza_id=0101000 to 0104000).
			// ABR records none of them under 烏丸通今出川上る, where it records 岡松町.
			name:                 "issue499-1 [京都府京都市上京区烏丸通今出川上る亀屋町] town name shared by several towns",
			query:                query("京都府京都市上京区烏丸通今出川上る亀屋町"),
			wantMatchLevel:       model.MatchLevelCity,
			wantMatchedAddress:   "京都府京都市上京区",
			wantUnmatchedAddress: []string{"烏丸通今出川上る亀屋町"},
			wantStructured:       map[string]any{FieldOazaCho: nil, FieldKyotoSt: nil},
		},
		{
			// 中京区 has several towns named 梅屋町, and lot 358 is in one of them.
			// ABR records 虎屋町 under 烏丸通御池下る, which the address does not name.
			name:                 "issue499-2 [京都府京都市中京区烏丸御池下ル梅屋町３５８番地] lot in the written town",
			query:                query("京都府京都市中京区烏丸御池下ル梅屋町３５８番地"),
			wantMatchLevel:       model.MatchLevelCity,
			wantMatchedAddress:   "京都府京都市中京区",
			wantUnmatchedAddress: []string{"烏丸御池下ル梅屋町358"},
			wantStructured:       map[string]any{FieldOazaCho: nil, FieldKyotoSt: nil},
		},
		{
			// ABR records this place both as 笹屋町 with 三丁目 (lg_code=261025 machiaza_id=0192003)
			// and as 笹屋町三丁目 under 笹屋町通千本東入 (lg_code=261025 machiaza_id=1778102).
			// The fuzzy search answers the same town, written with 通.
			name:                 "issue499-3 [京都府京都市上京区笹屋町千本東入笹屋町三丁目６２３番地] chome recorded inside the town name",
			query:                query("京都府京都市上京区笹屋町千本東入笹屋町三丁目６２３番地"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "京都府京都市上京区笹屋町通千本東入笹屋町三丁目",
			wantUnmatchedAddress: []string{"623"},
			wantStructured:       map[string]any{FieldOazaCho: "笹屋町三丁目", FieldKyotoSt: "笹屋町通千本東入"},
		},
		{
			// lg_code=261025 machiaza_id=1774102
			name:                 "issue499-4 [京都府京都市上京区笹屋町千本西入笹屋四丁目２７３番３] chome recorded inside the town name",
			query:                query("京都府京都市上京区笹屋町千本西入笹屋四丁目２７３番３"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "京都府京都市上京区笹屋町通千本西入笹屋四丁目",
			wantUnmatchedAddress: []string{"273-3"},
			wantStructured:       map[string]any{FieldOazaCho: "笹屋四丁目", FieldKyotoSt: "笹屋町通千本西入"},
		},
		{
			// ABR records 舟屋町 (lg_code=261041 machiaza_id=0411000), which holds lot 405,
			// and 船屋町 under 御幸町通錦小路上る (lg_code=261041 machiaza_id=0410105) as different towns.
			// The search folds 舟 into 船, so only the town names tell the two apart.
			name:                 "issue499-5 [京都府京都市中京区御幸町錦小路上る舟屋町４０５番地] town differing by a variant character",
			query:                query("京都府京都市中京区御幸町錦小路上る舟屋町４０５番地"),
			wantMatchLevel:       model.MatchLevelCity,
			wantMatchedAddress:   "京都府京都市中京区",
			wantUnmatchedAddress: []string{"御幸町錦小路上る舟屋町405"},
			wantStructured:       map[string]any{FieldOazaCho: nil, FieldKyotoSt: nil},
		},
	})
}
