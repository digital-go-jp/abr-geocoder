package transform

import (
	"github.com/digital-go-jp/abr-geocoder/abrg/internal/normalize"
	"github.com/digital-go-jp/abr-geocoder/abrg/internal/util"
)

// afterNoSteps are the steps of basicNormalizedSteps that follow the reading of の between numerals.
var afterNoSteps = []normalize.TransformStep{
	hiraganaToKatakana,
	AddColon,
	KanjiToArabic,
	// expandSapporoJou must run after KanjiToArabic
	// because its regex matches Arabic digits only (e.g. 北3西1),
	// so kanji input like 北三西一 needs to be converted to 北3西1 first.
	expandSapporoJou,
	ChomeToSymbol,
	normalize.NormalizeSpaces,
}

// The steps are pure functions with no mutable state,
// so the pipelines are safe to share as package-level vars.
var (
	// basicNormalizedSteps handles text that BasicNormalize and StandardizeSpecialChars already ran on,
	// so it leaves out the steps those cover.
	basicNormalizedSteps = append([]normalize.TransformStep{
		util.RemoveOazaAza,
		kanjiNoToHyphen,
	}, afterNoSteps...)

	// nameWithNoSteps is basicNormalizedSteps without kanjiNoToHyphen.
	// It keeps の between numerals as a part of a town name (五之三町), as dbSteps does.
	nameWithNoSteps = append([]normalize.TransformStep{
		util.RemoveOazaAza,
	}, afterNoSteps...)

	// dbSteps handles database records (oaza_cho, koaza, etc.).
	// They are place names with no trailing address number, so AddColon is omitted.
	dbSteps = []normalize.TransformStep{
		normalize.RemoveDefaultIgnorable,
		StandardizeSpecialChars,
		normalize.NFKCNormalize,
		normalize.NormalizeDashes,
		util.RemoveOazaAza,
		hiraganaToKatakana,
		KanjiToArabic,
		ChomeToSymbol,
		normalize.NormalizeSpaces,
	}
)

// TextForBasicNormalized transforms text that was already processed by BasicNormalize.
func TextForBasicNormalized(s string) (string, bool) {
	if s == "" {
		return s, false
	}
	return normalize.ApplySteps(s, basicNormalizedSteps)
}

// TextForBasicNormalizedKeepingNo transforms text as TextForBasicNormalized does,
// except that の between numerals stays as a part of a town name (五之三町).
func TextForBasicNormalizedKeepingNo(s string) (string, bool) {
	if s == "" {
		return s, false
	}
	return normalize.ApplySteps(s, nameWithNoSteps)
}

// TextForDB transforms database records (oaza_cho, koaza, etc.).
func TextForDB(s string) (string, bool) {
	if s == "" {
		return s, false
	}
	return normalize.ApplySteps(s, dbSteps)
}
