package issues

import (
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// TestIssue464 covers towns whose name holds 丁目 followed by more of the name.
// Issue #464: 「丁目」という文字列を含む町字（大字・小字）がマッチせず、match_level が city になるケースがある
// https://github.com/digital-go-jp/abr-geocoder/issues/464
func TestIssue464(t *testing.T) {
	query := func(address string, category model.Category) model.MatchQuery {
		return model.MatchQuery{Address: address, Category: category, Pref: "all", Limit: 1}
	}

	runNormalizeTests(t, []normalizeTestCase{
		{
			// lg_code=261092 machiaza_id=0065000
			name:                 "issue464-1 [京都府京都市伏見区京町八丁目横町] oaza holding 丁目",
			query:                query("京都府京都市伏見区京町八丁目横町", model.CategoryBasic),
			wantMatchLevel:       model.MatchLevelMachiaza,
			wantMatchedAddress:   "京都府京都市伏見区京町八丁目横町",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldOazaCho: "京町八丁目横町", FieldChome: nil},
		},
		{
			// lg_code=202053 machiaza_id=0088101
			name:                 "issue464-2 [長野県飯田市白山町三丁目東] koaza holding 丁目",
			query:                query("長野県飯田市白山町三丁目東", model.CategoryBasic),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "長野県飯田市白山町三丁目東",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldOazaCho: "白山町", FieldKoaza: "三丁目東"},
		},
		{
			// lg_code=042153 machiaza_id=0127104
			name:                 "issue464-3 [宮城県大崎市古川清水字三丁目押切] koaza holding 字 and 丁目",
			query:                query("宮城県大崎市古川清水字三丁目押切", model.CategoryAll),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "宮城県大崎市古川清水字三丁目押切",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldOazaCho: "古川清水", FieldKoaza: "字三丁目押切"},
		},
		{
			// 渡辺 is a block of 久太郎町４丁目, not a part of a town name.
			name:                 "issue464-4 [大阪府大阪市中央区久太郎町四丁目渡辺3号] block named in kanji after 丁目",
			query:                query("大阪府大阪市中央区久太郎町四丁目渡辺3号", model.CategoryAll),
			wantMatchLevel:       model.MatchLevelResidentialDetail,
			wantMatchedAddress:   "大阪府大阪市中央区久太郎町４丁目渡辺-3",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldChome: "４丁目", FieldBlkNum: "渡辺"},
		},
		{
			// A building name written right after the numbers is not a part of a town name.
			// ABR writes the town with 塚 (U+FA10).
			// lg_code=281051 machiaza_id=0009007
			name:                 "issue464-5 [兵庫県神戸市兵庫区塚本通７丁目１－１４－１０１号オーイービルディング] building name after the numbers",
			query:                query("兵庫県神戸市兵庫区塚本通７丁目１－１４－１０１号オーイービルディング", model.CategoryAll),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "兵庫県神戸市兵庫区塚本通７丁目",
			wantUnmatchedAddress: []string{"1-14-101号オーイービルディング"},
			wantStructured:       map[string]any{FieldOazaCho: "塚本通", FieldChome: "７丁目"},
		},
	})
}
