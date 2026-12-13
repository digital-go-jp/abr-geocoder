package matching

import (
	"reflect"
	"testing"
)

func TestNumberedKoazaForms(t *testing.T) {
	tests := []struct {
		name        string
		addr        string
		wantWritten string
		want        []koazaForm
	}{
		{
			name: "第N号 before the lot number",
			addr: "福井県あわら市下番第23号2-14", wantWritten: "第23号",
			want: []koazaForm{
				{"福井県あわら市下番23字2-14", "23字"},
				{"福井県あわら市下番23号2-14", "23号"},
			},
		},
		{
			name: "N号 before the lot number",
			addr: "福井県あわら市中番9号1", wantWritten: "9号",
			want: []koazaForm{
				{"福井県あわら市中番9字1", "9字"},
				{"福井県あわら市中番第9号1", "第9号"},
			},
		},
		{
			name: "N字 before the lot number",
			addr: "福井県小浜市湊9字22", wantWritten: "9字",
			want: []koazaForm{
				{"福井県小浜市湊第9号22", "第9号"},
				{"福井県小浜市湊9号22", "9号"},
			},
		},
		{
			name: "Nの部 before the lot number",
			addr: "石川県羽咋郡宝達志水町小川2の部75-1", wantWritten: "2の部",
			want: []koazaForm{
				{"石川県羽咋郡宝達志水町小川2部75-1", "2部"},
				{"石川県羽咋郡宝達志水町小川二75-1", "二"},
				{"石川県羽咋郡宝達志水町小川2字75-1", "2字"},
			},
		},
		{
			name: "N部 in kanji before the lot number",
			addr: "石川県羽咋市柳田町七弐部71", wantWritten: "七弐部",
			want: []koazaForm{
				{"石川県羽咋市柳田町七二71", "七二"},
				{"石川県羽咋市柳田町72字71", "72字"},
			},
		},
		{
			name: "N部 above a hundred in kanji",
			addr: "石川県七尾市大田町百二部1", wantWritten: "百二部",
			want: []koazaForm{
				{"石川県七尾市大田町一〇二1", "一〇二"},
				{"石川県七尾市大田町102字1", "102字"},
			},
		},
		{name: "部 at the end", addr: "石川県珠洲市飯田町2部"},
		{name: "部 after a lot number", addr: "石川県七尾市中島町横見壱16-1部1号室"},
		{name: "部 in the building part", addr: "東京都港区芝1-2-3 第2部101"},
		{name: "号 after a block number", addr: "東京都千代田区霞が関1-3-1号101"},
		{name: "号 in the building part", addr: "東京都港区芝1-2-3 メゾン5号101"},
		{name: "号 at the end", addr: "福井県あわら市下番第23号"},
		{name: "no numbered koaza", addr: "東京都千代田区霞が関1-3-1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			written, got := numberedKoazaForms(tt.addr)
			if written != tt.wantWritten || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("numberedKoazaForms(%q) = %q, %v, want %q, %v", tt.addr, written, got, tt.wantWritten, tt.want)
			}
		})
	}
}
