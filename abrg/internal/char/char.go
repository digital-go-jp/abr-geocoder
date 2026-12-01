// Package char provides shared character classification helpers for address
// processing. It sits below every other internal package and must stay free
// of dependencies on them.
package char

import "strings"

// IsASCIIDigit reports whether c is an ASCII digit ('0'–'9').
func IsASCIIDigit[T byte | rune](c T) bool {
	return c >= '0' && c <= '9'
}

// IsDigit reports whether r is an ASCII digit or its full-width form ('０'–'９').
func IsDigit(r rune) bool {
	return IsASCIIDigit(r) || (r >= '０' && r <= '９')
}

// wideASCIIOffset separates a full-width form ('！'–'～') from the ASCII character it stands for.
const wideASCIIOffset = '！' - '!'

// NarrowASCII returns s with the full-width forms of ASCII characters replaced by the ASCII characters.
func NarrowASCII(s string) string {
	isWide := func(r rune) bool { return r >= '！' && r <= '～' }
	if !strings.ContainsFunc(s, isWide) {
		return s
	}
	return strings.Map(func(r rune) rune {
		if isWide(r) {
			return r - wideASCIIOffset
		}
		return r
	}, s)
}

// KatakanaNumberChars is the katakana range an address number is written with,
// as a regex character class. It leaves out the small kana and the long vowel
// mark, which only ever belong to a name.
const KatakanaNumberChars = "ア-ン"

// IsKatakanaNumberChar reports whether r is in KatakanaNumberChars.
func IsKatakanaNumberChar(r rune) bool {
	return r >= 'ア' && r <= 'ン'
}
