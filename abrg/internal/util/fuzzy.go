package util

import "strings"

// EditDistance returns the edit distance the fuzzy search measures between a and b.
// Inserting or deleting an ASCII character costs 1 and any other character 3.
// A wrong kanji or kana therefore weighs three times as much as a wrong digit.
// MaxEditDistance is set on this scale.
// Substituting costs as much as the heavier of the two characters.
// A small kana and its full-size form are the same character.
func EditDistance(a, b string) int {
	rb := []rune(b)
	// row[j] is the distance between the characters of a read so far and the first j of b.
	row := make([]int, len(rb)+1)
	for j, y := range rb {
		rb[j] = FullSizeKana(y)
		row[j+1] = row[j] + editCost(y)
	}
	for _, x := range a {
		x = FullSizeKana(x)
		cx := editCost(x)
		diag := row[0]
		row[0] += cx
		for j, y := range rb {
			above := row[j+1]
			if x == y {
				row[j+1] = diag
			} else {
				cy := editCost(y)
				row[j+1] = min(diag+max(cx, cy), above+cx, row[j]+cy)
			}
			diag = above
		}
	}
	return row[len(rb)]
}

// editCost returns what inserting or deleting r costs.
func editCost(r rune) int {
	if r < 0x80 {
		return 1
	}
	return 3
}

// FullSizeKana returns the full-size form of a small katakana, and any other character as it is.
// The fuzzy search compares addresses through it.
// Addresses write the same name with either size, as in 八ッ口 and 八ツ口.
// ヵ and ヶ are not among them, because the normalization reads both as ガ.
func FullSizeKana(r rune) rune {
	switch r {
	case 'ァ', 'ィ', 'ゥ', 'ェ', 'ォ', 'ッ', 'ャ', 'ュ', 'ョ', 'ヮ':
		// Each of these sits one code point before its full-size form.
		return r + 1
	}
	if 'ㇰ' <= r && r <= 'ㇿ' {
		return extendedFullSizeKana[r-'ㇰ']
	}
	return r
}

// extendedFullSizeKana is the full-size forms of the small katakana of the phonetic extensions block, ㇰ to ㇿ in code point order.
var extendedFullSizeKana = []rune("クシストヌハヒフヘホムラリルレロ")

// WithFullSizeKana returns s with every small kana as its full-size form.
// Both forms take the same number of bytes, so byte offsets hold across the two strings.
func WithFullSizeKana(s string) string {
	return strings.Map(FullSizeKana, s)
}

// SmallKana is the characters FullSizeKana changes.
const SmallKana = "ァィゥェォッャュョヮㇰㇱㇲㇳㇴㇵㇶㇷㇸㇹㇺㇻㇼㇽㇾㇿ"

// FullSizeKanaOf is what FullSizeKana changes each character of SmallKana to, in the same order.
var FullSizeKanaOf = WithFullSizeKana(SmallKana)

// HasSmallKana reports whether s has a character FullSizeKana changes.
func HasSmallKana(s string) bool {
	return strings.ContainsAny(s, SmallKana)
}
