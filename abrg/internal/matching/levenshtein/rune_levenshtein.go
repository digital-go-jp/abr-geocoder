package levenshtein

import "github.com/digital-go-jp/abr-geocoder/abrg/internal/util"

// runeLevenshtein computes the Levenshtein distance between two strings
// using Unicode code points (runes), not bytes. This gives correct edit
// distances for multibyte characters like Japanese kanji.
// A small kana and its full-size form are the same character, as in util.EditDistance.
func runeLevenshtein(a, b string) int {
	return runeLevenshteinFrom([]rune(a), b)
}

// runeLevenshteinFrom is runeLevenshtein with the first operand already decoded,
// so a caller comparing one string against many candidates decodes it only once.
func runeLevenshteinFrom(ra []rune, b string) int {
	return runeDistance(ra, b, true)
}

// runeDistance returns the Levenshtein distance between ra and b.
// With foldKana a small kana and its full-size form are the same character.
func runeDistance(ra []rune, b string, foldKana bool) int {
	rb := []rune(b)
	la, lb := len(ra), len(rb)

	if la == 0 {
		return lb
	}
	if lb == 0 {
		return la
	}

	// Two-row DP with swap to avoid per-iteration allocation.
	prev := make([]int, lb+1)
	curr := make([]int, lb+1)
	for j := range prev {
		prev[j] = j
	}

	for i := 1; i <= la; i++ {
		curr[0] = i
		for j := 1; j <= lb; j++ {
			cost := 1
			if x, y := ra[i-1], rb[j-1]; x == y || foldKana && util.FullSizeKana(x) == util.FullSizeKana(y) {
				cost = 0
			}
			curr[j] = min(
				prev[j]+1,      // deletion
				curr[j-1]+1,    // insertion
				prev[j-1]+cost, // substitution
			)
		}
		prev, curr = curr, prev
	}

	return prev[lb]
}
