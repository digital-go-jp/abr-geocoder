package issues

import (
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// TestIssue522 covers addresses that leave the county out
// and write the town or village in a spelling other than the one ABR records.
// ABR records 七ヶ浜町, 七ヶ宿町, 関ケ原町, 吉野ヶ里町, 日の出町, 六ヶ所村, and 中之条町.
// Issue #522: 郡名を省略した住所で、町村名の表記が ABR と異なると pref になる
// https://github.com/digital-go-jp/abr-geocoder/issues/522
func TestIssue522(t *testing.T) {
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
			name:                 "issue522-1 [宮城県七ケ浜町東宮浜字丑谷辺５番地の５] large ケ for ヶ",
			query:                query("宮城県七ケ浜町東宮浜字丑谷辺５番地の５"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "宮城県宮城郡七ヶ浜町東宮浜字丑谷辺",
			wantUnmatchedAddress: []string{"5-5"},
		},
		{
			name:                 "issue522-2 [宮城県七ケ宿町字関１２６番地] large ケ for ヶ",
			query:                query("宮城県七ケ宿町字関１２６番地"),
			wantMatchLevel:       model.MatchLevelParcel,
			wantMatchedAddress:   "宮城県刈田郡七ヶ宿町字関126",
			wantUnmatchedAddress: nil,
		},
		{
			name:                 "issue522-3 [岐阜県関ヶ原町大字関ケ原８９４番地の５８] small ヶ for ケ",
			query:                query("岐阜県関ヶ原町大字関ケ原８９４番地の５８"),
			wantMatchLevel:       model.MatchLevelParcel,
			wantMatchedAddress:   "岐阜県不破郡関ケ原町大字関ケ原894-58",
			wantUnmatchedAddress: nil,
		},
		{
			name:                 "issue522-4 [佐賀県吉野ケ里町吉田３２１番地２] large ケ for ヶ",
			query:                query("佐賀県吉野ケ里町吉田３２１番地２"),
			wantMatchLevel:       model.MatchLevelParcel,
			wantMatchedAddress:   "佐賀県神埼郡吉野ヶ里町吉田321-2",
			wantUnmatchedAddress: nil,
		},
		{
			name:                 "issue522-5 [東京都日ノ出町大字平井２７８０番地] katakana ノ for の",
			query:                query("東京都日ノ出町大字平井２７８０番地"),
			wantMatchLevel:       model.MatchLevelMachiaza,
			wantMatchedAddress:   "東京都西多摩郡日の出町大字平井",
			wantUnmatchedAddress: []string{"2780"},
		},
		{
			name:                 "issue522-6 [青森県六ケ所村大字尾駮字野附１番地] large ケ for ヶ",
			query:                query("青森県六ケ所村大字尾駮字野附１番地"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "青森県上北郡六ヶ所村大字尾駮字野附",
			wantUnmatchedAddress: []string{"1"},
		},
		{
			name:                 "issue522-7 [群馬県中ノ条町大字中之条町１０９１番地] ノ for 之",
			query:                query("群馬県中ノ条町大字中之条町１０９１番地"),
			wantMatchLevel:       model.MatchLevelParcel,
			wantMatchedAddress:   "群馬県吾妻郡中之条町大字中之条町1091",
			wantUnmatchedAddress: nil,
		},
		{
			name:                 "issue522-8 [宮城県七ヶ浜町東宮浜字丑谷辺５番地の５] spelling of ABR",
			query:                query("宮城県七ヶ浜町東宮浜字丑谷辺５番地の５"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "宮城県宮城郡七ヶ浜町東宮浜字丑谷辺",
			wantUnmatchedAddress: []string{"5-5"},
		},
	})
}
