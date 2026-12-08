package matching

import (
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/transform"
)

func TestInsertCounty(t *testing.T) {
	n := &Impl{countyCities: map[string]map[string]string{
		"宮城県": {"涌谷町": "遠田郡", transform.NameKey("七ヶ浜町"): "宮城郡"},
		"北海道": {"釧路町": "釧路郡"},
		"東京都": {transform.NameKey("日の出町"): "西多摩郡"},
		"群馬県": {transform.NameKey("中之条町"): "吾妻郡"},
	}}
	tests := []struct {
		addr string
		want string
	}{
		{"宮城県涌谷町字本町", "宮城県遠田郡涌谷町字本町"},
		{"北海道釧路町", "北海道釧路郡釧路町"},
		{"宮城県遠田郡涌谷町", "宮城県遠田郡涌谷町"},
		{"北海道釧路市", "北海道釧路市"},
		{"涌谷町", "涌谷町"},
		{"三重県多気町", "三重県多気町"},
		{"宮城県七ヶ浜町東宮浜", "宮城県宮城郡七ヶ浜町東宮浜"},
		{"宮城県七ケ浜町東宮浜", "宮城県宮城郡七ケ浜町東宮浜"},
		{"東京都日ノ出町大字平井", "東京都西多摩郡日ノ出町大字平井"},
		{"群馬県中ノ条町", "群馬県吾妻郡中ノ条町"},
	}

	for _, tt := range tests {
		t.Run(tt.addr, func(t *testing.T) {
			if got := n.insertCounty(tt.addr); got != tt.want {
				t.Errorf("insertCounty(%q) = %q, want %q", tt.addr, got, tt.want)
			}
		})
	}
}
