package issues

import (
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// TestIssue458 covers a building name written right after N番のM or N番地のM.
// The lot number is split from the building name, so the numbers in the name are not read as the lot.
// lg_code=122203 machiaza_id=0039002 (西初石2丁目) holds parcel 926-3.
// lg_code=472077 machiaza_id=0009000 (字新川) holds parcel 440-7.
// Issue #458: 「N番のM」「N番地のM」の直後の建物名が番号から切り離されない
// https://github.com/digital-go-jp/abr-geocoder/issues/458
func TestIssue458(t *testing.T) {
	query := func(address string) model.MatchQuery {
		return model.MatchQuery{Address: address, Category: model.CategoryAll, Pref: "all", Limit: 1}
	}

	runNormalizeTests(t, []normalizeTestCase{
		{
			name:                 "issue458-1 [千葉県流山市西初石２丁目９２６番の３プライムガーデン初石６１５] 番の",
			query:                query("千葉県流山市西初石２丁目９２６番の３プライムガーデン初石６１５"),
			wantMatchLevel:       model.MatchLevelParcel,
			wantMatchedAddress:   "千葉県流山市西初石２丁目926-3",
			wantUnmatchedAddress: []string{"プライムガーデン初石615"},
			wantStructured:       map[string]any{FieldPrcNum1: "926", FieldPrcNum2: "3"},
		},
		{
			name:                 "issue458-2 [沖縄県石垣市字新川４４０番地の７グリーンハイツ川花３－Ｆ] 番地の",
			query:                query("沖縄県石垣市字新川４４０番地の７グリーンハイツ川花３－Ｆ"),
			wantMatchLevel:       model.MatchLevelParcel,
			wantMatchedAddress:   "沖縄県石垣市字新川440-7",
			wantUnmatchedAddress: []string{"グリーンハイツ川花3-F"},
			wantStructured:       map[string]any{FieldPrcNum1: "440", FieldPrcNum2: "7"},
		},
		{
			name:                 "issue458-3 [沖縄県石垣市字新川４４０番地ノ７グリーンハイツ川花３－Ｆ] 番地ノ",
			query:                query("沖縄県石垣市字新川４４０番地ノ７グリーンハイツ川花３－Ｆ"),
			wantMatchLevel:       model.MatchLevelParcel,
			wantMatchedAddress:   "沖縄県石垣市字新川440-7",
			wantUnmatchedAddress: []string{"グリーンハイツ川花3-F"},
			wantStructured:       map[string]any{FieldPrcNum1: "440", FieldPrcNum2: "7"},
		},
	})
}
