package transform

import (
	"strings"
	"unicode"
)

// hiraganaToKatakana converts hiragana characters to katakana.
func hiraganaToKatakana(s string) (string, bool) {
	changed := false
	result := strings.Map(func(r rune) rune {
		// Hiragana range: U+3041-U+3096 and U+309D-U+309F
		if unicode.In(r, unicode.Hiragana) {
			// Katakana offset is +96 (0x60) from Hiragana
			changed = true
			return r + 0x60
		}
		return r
	}, s)
	return result, changed
}

// NameKey returns name with the spellings a place name is written in folded into one,
// so that 七ヶ浜町 and 七ケ浜町, or 日の出町 and 日ノ出町, give the same key.
// The key of a name is a prefix of the key of an address starting with it,
// as long as no replacement spans the end of the name.
func NameKey(name string) string {
	name, _ = StandardizeSpecialChars(name)
	name, _ = hiraganaToKatakana(name)
	return name
}
