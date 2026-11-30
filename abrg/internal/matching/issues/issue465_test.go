package issues

import (
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// TestIssue465 covers a lot number written with 番地 and followed by a hyphen
// and a building name that does not start with a digit.
// The 番地 still becomes a hyphen, so the lot number is matched and the
// building name is left unmatched.
// Issue #465: 「N番地M」の直後にハイフンと数字以外の文字が続くと、番地がハイフンに変わらない
// https://github.com/digital-go-jp/abr-geocoder/issues/465
func TestIssue465(t *testing.T) {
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
			// The same result as without the hyphen.
			// lg_code=122041 machiaza_id=0004003 holds 18-11 as a residence,
			// which an address written with 番地 does not reach.
			name:                 "issue465-1 [千葉県船橋市市場三丁目１８番地１１－レクセルマンション船橋３０３号] residence written with 番地",
			query:                query("千葉県船橋市市場三丁目１８番地１１－レクセルマンション船橋３０３号"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "千葉県船橋市市場3丁目",
			wantUnmatchedAddress: []string{"18-11", "-レクセルマンション船橋303号"},
		},
		{
			// lg_code=132209 machiaza_id=0006001 holds lot 443-3.
			name:                 "issue465-2 [東京都東大和市蔵敷一丁目４４３番地３－小嶋荘２０７号] lot",
			query:                query("東京都東大和市蔵敷一丁目４４３番地３－小嶋荘２０７号"),
			wantMatchLevel:       model.MatchLevelParcel,
			wantMatchedAddress:   "東京都東大和市蔵敷1丁目443-3",
			wantUnmatchedAddress: []string{"-小嶋荘207号"},
		},
		{
			// lg_code=131016 machiaza_id=0053001 holds lot 6-11.
			name:                 "issue465-3 [東京都千代田区麹町一丁目６番地１１‐Ｇポイントビル６階] lot",
			query:                query("東京都千代田区麹町一丁目６番地１１‐Ｇポイントビル６階"),
			wantMatchLevel:       model.MatchLevelParcel,
			wantMatchedAddress:   "東京都千代田区麹町一丁目6-11",
			wantUnmatchedAddress: []string{"-Gポイントビル6階"},
		},
		{
			// lg_code=131016 machiaza_id=0055000 holds lot 1-2.
			name:                 "issue465-4 [東京都千代田区二番町１番地２－番町ハイム４０４号室] town ending in 番町",
			query:                query("東京都千代田区二番町１番地２－番町ハイム４０４号室"),
			wantMatchLevel:       model.MatchLevelParcel,
			wantMatchedAddress:   "東京都千代田区二番町1-2",
			wantUnmatchedAddress: []string{"-番町ハイム404号室"},
		},
		{
			// lg_code=111031 machiaza_id=0016001 holds lot 601-2.
			name:                 "issue465-5 [埼玉県さいたま市大宮区北袋町１丁目６０１番地２－Ｆ１０６９] floor after hyphen",
			query:                query("埼玉県さいたま市大宮区北袋町１丁目６０１番地２－Ｆ１０６９"),
			wantMatchLevel:       model.MatchLevelParcel,
			wantMatchedAddress:   "埼玉県さいたま市大宮区北袋町1丁目601-2",
			wantUnmatchedAddress: []string{"-F1069"},
		},
	})
}
