package issues

import (
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// TestIssue514 covers text written right after a chome when the town is found by the fuzzy search.
// The town and the match level stay as they are, and the text is reported as unmatched.
// Issue #514: fuzzy 検索で一致した町字で、丁目の後方の文字が unmatched_address に出力されない
// https://github.com/digital-go-jp/abr-geocoder/issues/514
func TestIssue514(t *testing.T) {
	query := func(address string) model.MatchQuery {
		return model.MatchQuery{Address: address, Category: model.CategoryAll, Pref: "all", Limit: 1}
	}

	runNormalizeTests(t, []normalizeTestCase{
		{
			name:                 "issue514-1 [兵庫県神戸市中央区北狭通三丁目２４番屋敷] chome of a town with another name",
			query:                query("兵庫県神戸市中央区北狭通三丁目２４番屋敷"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "兵庫県神戸市中央区北長狭通３丁目",
			wantUnmatchedAddress: []string{"24番屋敷"},
		},
		{
			name:                 "issue514-2 [東京都千代田区紀尾井町三丁目２９号] chome that the town does not have",
			query:                query("東京都千代田区紀尾井町三丁目２９号"),
			wantMatchLevel:       model.MatchLevelMachiaza,
			wantMatchedAddress:   "東京都千代田区紀尾井町",
			wantUnmatchedAddress: []string{"29号"},
		},
		{
			name:                 "issue514-3 [東京都渋谷区桜丘町四丁目１４ＶＯＲＴ渋谷桜丘３階] number after a chome that the town does not have",
			query:                query("東京都渋谷区桜丘町四丁目１４ＶＯＲＴ渋谷桜丘３階"),
			wantMatchLevel:       model.MatchLevelMachiaza,
			wantMatchedAddress:   "東京都渋谷区桜丘町",
			wantUnmatchedAddress: []string{"14VORT渋谷桜丘3階"},
		},
		{
			name:                 "issue514-4 [東京都渋谷区桜丘町四丁目1LDK] number after a chome that the town does not have is not matched as a lot",
			query:                query("東京都渋谷区桜丘町四丁目1LDK"),
			wantMatchLevel:       model.MatchLevelMachiaza,
			wantMatchedAddress:   "東京都渋谷区桜丘町",
			wantUnmatchedAddress: []string{"1LDK"},
		},
		{
			name:                 "issue514-5 [宮城県仙台市若林区六丁目字南３番先６街区１画地] oaza named 六丁目",
			query:                query("宮城県仙台市若林区六丁目字南３番先６街区１画地"),
			wantMatchLevel:       model.MatchLevelMachiaza,
			wantMatchedAddress:   "宮城県仙台市若林区六丁目",
			wantUnmatchedAddress: []string{"字南3番先", "6街区1画地"},
		},
		{
			name:                 "issue514-6 [京都府京都市下京区河原町通松原上ル二丁目富永町３５６ＳＡＫＵＲＡビル３Ｆ－１] town name going on after chome",
			query:                query("京都府京都市下京区河原町通松原上ル二丁目富永町３５６ＳＡＫＵＲＡビル３Ｆ－１"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "京都府京都市下京区河原町通松原上る二丁目富永町",
			wantUnmatchedAddress: []string{"356SAKURAビル3F-1"},
		},
		{
			name:                 "issue514-7 [京都府京都市東山区三条白川橋東入四丁目中之町２０３Ｓｃｈｉｌｆ神宮道１Ｆ] town with another chome and name",
			query:                query("京都府京都市東山区三条白川橋東入四丁目中之町２０３Ｓｃｈｉｌｆ神宮道１Ｆ"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "京都府京都市東山区三条通白川橋東入二丁目西町",
			wantUnmatchedAddress: []string{"中之町203Schilf神宮道1F"},
		},
		{
			name:                 "issue514-8 [埼玉県春日部市八丁目字樋篭１８６６番地] koaza after an oaza named 八丁目",
			query:                query("埼玉県春日部市八丁目字樋篭１８６６番地"),
			wantMatchLevel:       model.MatchLevelMachiaza,
			wantMatchedAddress:   "埼玉県春日部市八丁目",
			wantUnmatchedAddress: []string{"字樋篭1866"},
		},
	})
}
