package issues

import (
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// TestIssue507 covers text written right after a chome with no separator:
// a building name, a koaza, or a number in a form the chome has no lot for.
// Issue #507: 丁目の直後に続く文字が unmatched_address から消える
// https://github.com/digital-go-jp/abr-geocoder/issues/507
// Issue #508: 丁目の後ろに文字が続く住所が、ABR にある丁目に一致せず市区町村か大字で止まる
// https://github.com/digital-go-jp/abr-geocoder/issues/508
// Issue #509: 丁目の後ろが「文字＋数字＋号」で終わる住所で、unmatched_address に入力に無いハイフンが出る
// https://github.com/digital-go-jp/abr-geocoder/issues/509
func TestIssue507(t *testing.T) {
	query := func(address string) model.MatchQuery {
		return model.MatchQuery{Address: address, Category: model.CategoryAll, Pref: "all", Limit: 1}
	}

	runNormalizeTests(t, []normalizeTestCase{
		{
			name:                 "issue507-1 [北海道札幌市中央区北四条西６丁目自治会館５Ｆ] building name after chome",
			query:                query("北海道札幌市中央区北四条西６丁目自治会館５Ｆ"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "北海道札幌市中央区北４条西６丁目",
			wantUnmatchedAddress: []string{"自治会館5F"},
		},
		{
			name:                 "issue507-2 [山形県東根市中島通り１丁目３７号] number written with 号",
			query:                query("山形県東根市中島通り１丁目３７号"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "山形県東根市中島通り一丁目",
			wantUnmatchedAddress: []string{"37号"},
		},
		{
			name:                 "issue507-3 [兵庫県神戸市中央区北長狭通３丁目１６７番屋敷ノ５] number written with 番屋敷",
			query:                query("兵庫県神戸市中央区北長狭通３丁目１６７番屋敷ノ５"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "兵庫県神戸市中央区北長狭通３丁目",
			wantUnmatchedAddress: []string{"167番屋敷ノ5"},
		},
		{
			name:                 "issue507-4 [埼玉県さいたま市大宮区桜木町２丁目１９４Ｙ．Ｓビル３階] lot number before a name in latin letters",
			query:                query("埼玉県さいたま市大宮区桜木町２丁目１９４Ｙ．Ｓビル３階"),
			wantMatchLevel:       model.MatchLevelParcel,
			wantMatchedAddress:   "埼玉県さいたま市大宮区桜木町２丁目194",
			wantUnmatchedAddress: []string{"Y.Sビル3階"},
			wantStructured:       map[string]any{FieldChome: "２丁目", FieldPrcNum1: "194"},
		},
		{
			name:                 "issue507-5 [神奈川県相模原市南区相模大野７丁目３５パークスクエア相模大野１－５０６] block number before a name that ends in numbers",
			query:                query("神奈川県相模原市南区相模大野７丁目３５パークスクエア相模大野１－５０６"),
			wantMatchLevel:       model.MatchLevelResidentialBlock,
			wantMatchedAddress:   "神奈川県相模原市南区相模大野７丁目35",
			wantUnmatchedAddress: []string{"パークスクエア相模大野1-506"},
			wantStructured:       map[string]any{FieldChome: "７丁目"},
		},
		{
			name:                 "issue507-6 [滋賀県守山市守山５丁目字仁王ケ町１４６－７] koaza that ABR does not record",
			query:                query("滋賀県守山市守山５丁目字仁王ケ町１４６－７"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "滋賀県守山市守山五丁目",
			wantUnmatchedAddress: []string{"字仁王ケ町146-7"},
		},
		{
			name:                 "issue507-7 [愛媛県今治市桜井１丁目甲１６１３－１２] lot number with a kanji prefix",
			query:                query("愛媛県今治市桜井１丁目甲１６１３－１２"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "愛媛県今治市桜井１丁目",
			wantUnmatchedAddress: []string{"甲1613-12"},
		},
		{
			name:                 "issue507-8 [大阪府大阪市城東区森之宮２丁目第１１６号室] number between 第 and 号",
			query:                query("大阪府大阪市城東区森之宮２丁目第１１６号室"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "大阪府大阪市城東区森之宮２丁目",
			wantUnmatchedAddress: []string{"第116号室"},
		},
		{
			// The town name goes on after the chome, so the address is not split there.
			name:                 "issue507-9 [京都府京都市伏見区京町８丁目横町６３] town name that continues after chome",
			query:                query("京都府京都市伏見区京町８丁目横町６３"),
			wantMatchLevel:       model.MatchLevelMachiaza,
			wantMatchedAddress:   "京都府京都市伏見区京町八丁目横町",
			wantUnmatchedAddress: []string{"63"},
		},
		{
			name:                 "issue507-10 [大阪府大阪市中央区久太郎町4丁目渡辺3号] block named in kanji",
			query:                query("大阪府大阪市中央区久太郎町4丁目渡辺3号"),
			wantMatchLevel:       model.MatchLevelResidentialDetail,
			wantMatchedAddress:   "大阪府大阪市中央区久太郎町４丁目渡辺-3",
			wantUnmatchedAddress: nil,
		},
	})
}
