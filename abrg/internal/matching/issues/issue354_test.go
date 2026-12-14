package issues

import (
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// TestIssue354 covers a parcel number with a prefix written right after the
// town name, which matches no town as written and goes to the fuzzy search.
// The town before the prefix is taken, not another town whose name reads
// the prefix as one more character of its own.
// Issue #354: ヰ・ヱ で始まる地番が別の小字に落ちる
// https://github.com/digital-go-jp/abr-geocoder/issues/354
func TestIssue354(t *testing.T) {
	query := func(address string) model.MatchQuery {
		return model.MatchQuery{
			Address:  address,
			Category: model.CategoryAll,
			Pref:     "all",
			Limit:    1,
		}
	}

	runNormalizeTests(t, []normalizeTestCase{
		{
			// lg_code=104299 machiaza_id=0021000 (大字三島) holds the parcel ヰ6697.
			name:               "issue354-1 [群馬県吾妻郡東吾妻町大字三島ヰ6697番地]",
			query:              query("群馬県吾妻郡東吾妻町大字三島ヰ6697番地"),
			wantMatchLevel:     model.MatchLevelParcel,
			wantMatchedAddress: "群馬県吾妻郡東吾妻町大字三島ヰ6697",
			wantStructured:     map[string]any{FieldOazaCho: "大字三島", FieldKoaza: nil, FieldPrcNum1: "ヰ6697"},
		},
		{
			// The same holds for a prefix other than ヰ and ヱ.
			name:               "issue354-2 [群馬県吾妻郡東吾妻町大字三島ニ6697番地]",
			query:              query("群馬県吾妻郡東吾妻町大字三島ニ6697番地"),
			wantMatchLevel:     model.MatchLevelParcel,
			wantMatchedAddress: "群馬県吾妻郡東吾妻町大字三島ニ6697",
			wantStructured:     map[string]any{FieldOazaCho: "大字三島", FieldKoaza: nil, FieldPrcNum1: "ニ6697"},
		},
		{
			// lg_code=172073 machiaza_id=0066125 (柳田町 ヒ) holds the parcel ヱ145-1,
			// and 14字 is another koaza of 柳田町.
			name:               "issue354-3 [石川県羽咋市柳田町ヒヱ145番地1]",
			query:              query("石川県羽咋市柳田町ヒヱ145番地1"),
			wantMatchLevel:     model.MatchLevelParcel,
			wantMatchedAddress: "石川県羽咋市柳田町ヒヱ145-1",
			wantStructured: map[string]any{
				FieldOazaCho: "柳田町", FieldKoaza: "ヒ", FieldPrcNum1: "ヱ145", FieldPrcNum2: "1",
			},
		},
		{
			// の joins the koaza and the number.
			// 美川浜町 ソ (lg_code=172103, machiaza_id=0210101) holds 406-1 and no ノ406.
			name:               "issue354-4 [石川県白山市美川浜町ソの406の1] の between the koaza and the number",
			query:              query("石川県白山市美川浜町ソの406の1"),
			wantMatchLevel:     model.MatchLevelParcel,
			wantMatchedAddress: "石川県白山市美川浜町ソ406-1",
			wantStructured: map[string]any{
				FieldOazaCho: "美川浜町", FieldKoaza: "ソ", FieldPrcNum1: "406", FieldPrcNum2: "1",
			},
		},
		{
			// 千路町 ク holds ノ137-2, so the の is the prefix of the number here.
			name:               "issue354-5 [石川県羽咋市千路町クの137番地2] の that is a parcel prefix",
			query:              query("石川県羽咋市千路町クの137番地2"),
			wantMatchLevel:     model.MatchLevelParcel,
			wantMatchedAddress: "石川県羽咋市千路町クノ137-2",
			wantStructured: map[string]any{
				FieldOazaCho: "千路町", FieldKoaza: "ク", FieldPrcNum1: "ノ137", FieldPrcNum2: "2",
			},
		},
		{
			// The number is written in kanji numerals.
			name:               "issue354-6 [石川県白山市美川浜町ソの四〇六の一] の before a number in kanji numerals",
			query:              query("石川県白山市美川浜町ソの四〇六の一"),
			wantMatchLevel:     model.MatchLevelParcel,
			wantMatchedAddress: "石川県白山市美川浜町ソ406-1",
			wantStructured: map[string]any{
				FieldOazaCho: "美川浜町", FieldKoaza: "ソ", FieldPrcNum1: "406", FieldPrcNum2: "1",
			},
		},
		{
			// A katakana ノ may be a prefix or a koaza that ABR does not record,
			// so the lot without it is not taken.
			name:                 "issue354-7 [石川県白山市美川浜町ソノ406-1] katakana ノ between the koaza and the number",
			query:                query("石川県白山市美川浜町ソノ406-1"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "石川県白山市美川浜町ソ",
			wantUnmatchedAddress: []string{"ノ406-1"},
			wantStructured: map[string]any{
				FieldOazaCho: "美川浜町", FieldKoaza: "ソ", FieldPrcNum1: nil,
			},
		},
	})
}
