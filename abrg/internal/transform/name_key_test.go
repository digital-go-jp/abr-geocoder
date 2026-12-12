package transform

import "testing"

func TestNameKey(t *testing.T) {
	tests := []struct {
		name string
		a, b string
	}{
		{"small and large ケ", "七ヶ浜町", "七ケ浜町"},
		{"hiragana and katakana の", "日の出町", "日ノ出町"},
		{"之 and ノ", "中之条町", "中ノ条町"},
		{"が and ケ", "関が原町", "関ケ原町"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if ka, kb := NameKey(tt.a), NameKey(tt.b); ka != kb {
				t.Errorf("NameKey(%q) = %q, NameKey(%q) = %q, want equal", tt.a, ka, tt.b, kb)
			}
		})
	}
	if NameKey("涌谷町") == NameKey("湧水町") {
		t.Error("NameKey folds different names into one")
	}
}
