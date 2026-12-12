package issues

import (
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// TestIssue490 covers addresses whose first number after the town must not be read as a chome.
// Issue #490: 町字名の後の最初の数字が丁目として読まれ、入力と異なる丁目・地番に照合される
// https://github.com/digital-go-jp/abr-geocoder/issues/490
func TestIssue490(t *testing.T) {
	query := func(address string) model.MatchQuery {
		return model.MatchQuery{Address: address, Category: model.CategoryAll, Pref: "all", Limit: 1}
	}

	runNormalizeTests(t, []normalizeTestCase{
		{
			// No chome is numbered 821.
			// lg_code=032051 machiaza_id=0123000
			name:                 "issue490-1 [岩手県花巻市中北万丁目821-1] lot number beyond any chome",
			query:                query("岩手県花巻市中北万丁目821-1"),
			wantMatchLevel:       model.MatchLevelParcel,
			wantMatchedAddress:   "岩手県花巻市中北万丁目821-1",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldChome: nil, FieldPrcNum1: "821", FieldPrcNum2: "1"},
		},
		{
			// 湊新田 has 一丁目 and 二丁目 only, and no block 101.
			// lg_code=122033 machiaza_id=0074000
			name:                 "issue490-2 [千葉県市川市湊新田101-5] number beyond any chome",
			query:                query("千葉県市川市湊新田101-5"),
			wantMatchLevel:       model.MatchLevelMachiaza,
			wantMatchedAddress:   "千葉県市川市湊新田",
			wantUnmatchedAddress: []string{"101-5"},
			wantStructured:       map[string]any{FieldChome: nil, FieldBlkNum: nil},
		},
		{
			// The row without chome of 井深町 holds the residences.
			// 井深町一丁目 and 井深町二丁目 hold none.
			// lg_code=231053 machiaza_id=0009000
			name:                 "issue490-3 [愛知県名古屋市中村区井深町1-1] block of the row without chome",
			query:                query("愛知県名古屋市中村区井深町1-1"),
			wantMatchLevel:       model.MatchLevelResidentialDetail,
			wantMatchedAddress:   "愛知県名古屋市中村区井深町1-1",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldChome: nil, FieldBlkNum: "1", FieldRsdtNum: "1"},
		},
		{
			// The row holds residence 1-5 and lot 5.
			// lg_code=231053 machiaza_id=0009000
			name:                 "issue490-4 [愛知県名古屋市中村区井深町1-5] residence before a lot that drops the first number",
			query:                query("愛知県名古屋市中村区井深町1-5"),
			wantMatchLevel:       model.MatchLevelResidentialDetail,
			wantMatchedAddress:   "愛知県名古屋市中村区井深町1-5",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldChome: nil, FieldBlkNum: "1", FieldRsdtNum: "5", FieldPrcNum1: nil},
		},
		{
			// lg_code=231053 machiaza_id=0009000
			name:                 "issue490-5 [愛知県名古屋市中村区井深町1番1-203号] room number before 号",
			query:                query("愛知県名古屋市中村区井深町1番1-203号"),
			wantMatchLevel:       model.MatchLevelResidentialDetail,
			wantMatchedAddress:   "愛知県名古屋市中村区井深町1-1",
			wantUnmatchedAddress: []string{"-203"},
			wantStructured:       map[string]any{FieldChome: nil, FieldBlkNum: "1", FieldRsdtNum: "1"},
		},
		{
			// The row without chome of 本町 holds block 1 with no residence numbers, and lot 1-5.
			// lg_code=222101 machiaza_id=0119000
			name:                 "issue490-6 [静岡県富士市本町1-5] lot before a block without the residence number",
			query:                query("静岡県富士市本町1-5"),
			wantMatchLevel:       model.MatchLevelParcel,
			wantMatchedAddress:   "静岡県富士市本町1-5",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldChome: nil, FieldBlkNum: nil, FieldPrcNum1: "1", FieldPrcNum2: "5"},
		},
		{
			// The row without chome of 湊新田 holds block 1, and 湊新田一丁目 exists.
			// lg_code=122033 machiaza_id=0074001
			name:                 "issue490-10 [千葉県市川市湊新田1] single number stays a chome",
			query:                query("千葉県市川市湊新田1"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "千葉県市川市湊新田一丁目",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldChome: "一丁目", FieldBlkNum: nil},
		},
		{
			// Neither 湊新田二丁目 nor block 2 of the row without chome holds number 30.
			// lg_code=122033 machiaza_id=0074002
			name:                 "issue490-11 [千葉県市川市湊新田2-30-1] block alone does not replace the chome",
			query:                query("千葉県市川市湊新田2-30-1"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "千葉県市川市湊新田二丁目",
			wantUnmatchedAddress: []string{"2-30-1"},
			wantStructured:       map[string]any{FieldChome: "二丁目", FieldBlkNum: nil},
		},
		{
			// The chome rows of 舞浜 hold the residences, so the chome reading stays.
			// lg_code=122271 machiaza_id=0018002
			name:                 "issue490-7 [千葉県浦安市舞浜2-11] chome reading finds the residence",
			query:                query("千葉県浦安市舞浜2-11"),
			wantMatchLevel:       model.MatchLevelResidentialBlock,
			wantMatchedAddress:   "千葉県浦安市舞浜２丁目11",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldChome: "２丁目", FieldBlkNum: "11"},
		},
		{
			// 字下柳原 is a koaza of 大山 and holds no residence and no lot 3-1.
			// lg_code=062031 machiaza_id=0034102
			name:                 "issue490-8 [山形県鶴岡市大山字下柳原3-1] no chome after a koaza",
			query:                query("山形県鶴岡市大山字下柳原3-1"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "山形県鶴岡市大山字下柳原",
			wantUnmatchedAddress: []string{"3-1"},
			wantStructured:       map[string]any{FieldChome: nil, FieldKoaza: "字下柳原", FieldBlkNum: nil},
		},
		{
			// lg_code=062031 machiaza_id=0034103
			name:                 "issue490-9 [山形県鶴岡市大山字関根1番3号] no chome after a koaza with 番 and 号",
			query:                query("山形県鶴岡市大山字関根1番3号"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "山形県鶴岡市大山字関根",
			wantUnmatchedAddress: []string{"1-3"},
			wantStructured:       map[string]any{FieldChome: nil, FieldKoaza: "字関根", FieldBlkNum: nil},
		},
		{
			// 番 follows the first number, so it is a block of the row without chome.
			// lg_code=122033 machiaza_id=0074000
			name:                 "issue490-12 [千葉県市川市湊新田2番9-101号] room number before 号",
			query:                query("千葉県市川市湊新田2番9-101号"),
			wantMatchLevel:       model.MatchLevelResidentialDetail,
			wantMatchedAddress:   "千葉県市川市湊新田2-9",
			wantUnmatchedAddress: []string{"-101"},
			wantStructured:       map[string]any{FieldChome: nil, FieldBlkNum: "2", FieldRsdtNum: "9"},
		},
		{
			// 井深町一丁目 holds no lots, so its lots are filed under 井深町.
			// No lot 1-5 exists, and 一丁目5番地 is lot 5 of 井深町.
			// lg_code=231053 machiaza_id=0009000
			name:                 "issue490-13 [愛知県名古屋市中村区井深町1番地5] lot filed under the town",
			query:                query("愛知県名古屋市中村区井深町1番地5"),
			wantMatchLevel:       model.MatchLevelParcel,
			wantMatchedAddress:   "愛知県名古屋市中村区井深町5",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldChome: nil, FieldPrcNum1: "5", FieldPrcNum2: nil},
		},
		{
			// 若杉新１丁目 holds lots of its own, and lot 1 is one of them.
			// lg_code=163228 machiaza_id=0110001
			name:                 "issue490-16 [富山県中新川郡上市町若杉新1-1] lot under the chome row",
			query:                query("富山県中新川郡上市町若杉新1-1"),
			wantMatchLevel:       model.MatchLevelParcel,
			wantMatchedAddress:   "富山県中新川郡上市町若杉新１丁目1",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldChome: "１丁目", FieldPrcNum1: "1", FieldPrcNum2: nil},
		},
		{
			// 弁天通３丁目 holds no lots, so its lots are filed under 弁天通.
			// lg_code=141046 machiaza_id=0144000
			name:                 "issue490-17 [神奈川県横浜市中区弁天通3-39] lot filed under the town",
			query:                query("神奈川県横浜市中区弁天通3-39"),
			wantMatchLevel:       model.MatchLevelParcel,
			wantMatchedAddress:   "神奈川県横浜市中区弁天通39",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldChome: nil, FieldPrcNum1: "39", FieldPrcNum2: nil},
		},
		{
			// 中北万丁目 has no chome rows, and holds lot 3-1 and lot 1.
			// lg_code=032051 machiaza_id=0123000
			name:                 "issue490-14 [岩手県花巻市中北万丁目3-1] no chome row for the number",
			query:                query("岩手県花巻市中北万丁目3-1"),
			wantMatchLevel:       model.MatchLevelParcel,
			wantMatchedAddress:   "岩手県花巻市中北万丁目3-1",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldChome: nil, FieldPrcNum1: "3", FieldPrcNum2: "1"},
		},
		{
			// 湊新田 has no 九丁目, no block 9 and no lot 9-30.
			// The row without chome holds lot 30.
			// lg_code=122033 machiaza_id=0074000
			name:                 "issue490-15 [千葉県市川市湊新田9-30] lot of another number is not returned",
			query:                query("千葉県市川市湊新田9-30"),
			wantMatchLevel:       model.MatchLevelMachiaza,
			wantMatchedAddress:   "千葉県市川市湊新田",
			wantUnmatchedAddress: []string{"9-30"},
			wantStructured:       map[string]any{FieldChome: nil, FieldPrcNum1: nil},
		},
	})
}
