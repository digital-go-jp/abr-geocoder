// Package model defines data structures for API requests and responses.
package model

import (
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/char"
	"github.com/digital-go-jp/abr-geocoder/common/validate"
)

type MatchLevel string

const (
	MatchLevelUnknown           MatchLevel = "unknown"
	MatchLevelPrefecture        MatchLevel = "pref"
	MatchLevelCity              MatchLevel = "city"
	MatchLevelMachiaza          MatchLevel = "machiaza"
	MatchLevelMachiazaDetail    MatchLevel = "machiaza_detail"
	MatchLevelResidentialBlock  MatchLevel = "rsdtdsp_blk"
	MatchLevelResidentialDetail MatchLevel = "rsdtdsp_rsdt"
	MatchLevelParcel            MatchLevel = "parcel"
)

// All is a common constant representing "all" for various filters.
const All = "all"

// RsdtAddrFlgResidential is the rsdt_addr_flg value for 住居表示実施 (1).
const RsdtAddrFlgResidential = "1"

// MachiazaID constants
const (
	// UnknownMachiazaID represents an unknown machiaza (町字不明).
	UnknownMachiazaID = "0000000"
	// MachiazaIDLength is the standard length of a machiaza ID.
	MachiazaIDLength = 7
	// MachiazaBaseLength is the length of the base portion (first 4 digits).
	MachiazaBaseLength = 4
	// BaseMachiazaSuffix represents the suffix for base machiaza without chome ("000").
	BaseMachiazaSuffix = "000"
	// MaxChomeNumber is the maximum valid chome number per ABR specification.
	// ABR uses 001-100 for chome in the last 3 digits of machiaza_id.
	MaxChomeNumber = 100
)

// ParseChomeNumber returns the number digits writes and whether a chome can carry it.
func ParseChomeNumber(digits string) (int, bool) {
	n, err := strconv.Atoi(digits)
	return n, err == nil && n > 0 && n <= MaxChomeNumber
}

// IsBaseMachiazaID reports whether id is a base-level machiaza ID, i.e. its
// chome suffix is "000". IDs with an unexpected length count as base.
func IsBaseMachiazaID(id string) bool {
	return len(id) != MachiazaIDLength || id[MachiazaBaseLength:] == BaseMachiazaSuffix
}

// Lengths of the residence and parcel IDs as ABR writes them, with leading zeros.
const (
	BlkIDLength   = 3
	RsdtIDLength  = 3
	Rsdt2IDLength = 5
	PrcIDLength   = 15
)

// LgCode constants
// LgCode format: PPCCCX (6 digits, JIS X 0401 + JIS X 0402 + check digit)
//
// PP  = prefecture code (01-47)
// CCC = city/ward code (000 for prefecture-level)
// X   = check digit (modulus 11)
//
// Example: "131016" = Tokyo (13) + Chiyoda-ku (101) + check digit (6)
const (
	// LgCodeLength is the standard length of a local government code (6 digits).
	LgCodeLength = 6
	// LgCodePrefLength is the length of the prefecture portion (first 2 digits).
	LgCodePrefLength = 2
	// LgCodeCitySuffixEnd is the slice end index for extracting city suffix for base check.
	// Used to extract positions [2:5] (3 chars) to compare with BaseCitySuffix.
	LgCodeCitySuffixEnd = 5
	// BaseCitySuffix represents the suffix for prefecture-level records ("000").
	// Prefecture records have lg_code like "130001" where positions [2:5] = "000".
	BaseCitySuffix = "000"
)

// InPref reports whether lgCode belongs to the prefecture pref.
// Any lgCode belongs to pref All or "".
// The codes are compared as numbers, so pref "1" matches lg_code "011002".
func InPref(lgCode, pref string) bool {
	if pref == "" || pref == All {
		return true
	}
	want, err := validate.ParsePrefectureCode(pref)
	if err != nil || len(lgCode) < LgCodePrefLength {
		return false
	}
	got, err := strconv.Atoi(lgCode[:LgCodePrefLength])
	return err == nil && got == want
}

type Category string

const (
	CategoryAll         Category = All
	CategoryBasic       Category = "basic" // Prefecture, City, and Machiaza levels
	CategoryResidential Category = "rsdtdsp"
	CategoryParcel      Category = "parcel"
)

// Categories lists every category the engines implement.
var Categories = []Category{CategoryAll, CategoryBasic, CategoryResidential, CategoryParcel}

// Known reports whether c names a category the engines implement. The empty
// string is known: callers treat it as CategoryAll.
func (c Category) Known() bool {
	return c == "" || slices.Contains(Categories, c)
}

type NormalizeCategory string

const (
	NormalizeCategoryResidential  NormalizeCategory = "rsdtdsp"
	NormalizeCategoryParcel       NormalizeCategory = "parcel"
	NormalizeCategoryUndetermined NormalizeCategory = "undetermined"
	NormalizeCategoryUnknown      NormalizeCategory = "unknown"
)

type IDs struct {
	LgCode      *string `json:"lg_code"`
	MachiazaID  *string `json:"machiaza_id"`
	RsdtAddrFlg *string `json:"rsdt_addr_flg"`
	BlkID       *string `json:"blk_id"`
	RsdtID      *string `json:"rsdt_id"`
	Rsdt2ID     *string `json:"rsdt2_id"`
	PrcID       *string `json:"prc_id"`
}

// MachiazaData describes what the cache holds under a machiaza.
// The matcher reads the counts to pick the second-stage search.
// Names supplies the notation of the response.
// The rest is not part of any response.
type MachiazaData struct {
	HasChome     bool // The oaza has chome variations
	ParcelCount  int  // Parcel records under this machiaza
	RsdtdspCount int  // Residential records under this machiaza
	// Names holds the name columns as ABR writes them.
	// The matcher works on StructuredAddress, where full-width ASCII is narrowed.
	Names MachiazaNames
}

// MachiazaNames holds the name columns of a machiaza.
type MachiazaNames struct {
	KyotoSt, OazaCho, Chome, Koaza, MachiazaDist *string
}

// RestoreABRNames puts the names ABR writes back into r, in StructuredAddress and in MatchedAddress.
// A name the matcher replaced with its own, such as a chome built from the input, is left as it is.
func (r *MatchedResult) RestoreABRNames() {
	sa := &r.StructuredAddress
	narrowed := formatMachiazaNames(sa)
	names := r.Machiaza.Names
	restoreName(&sa.KyotoSt, names.KyotoSt)
	restoreName(&sa.OazaCho, names.OazaCho)
	restoreName(&sa.Chome, names.Chome)
	restoreName(&sa.Koaza, names.Koaza)
	restoreName(&sa.MachiazaDist, names.MachiazaDist)
	if written := formatMachiazaNames(sa); written != narrowed {
		r.MatchedAddress = strings.Replace(r.MatchedAddress, narrowed, written, 1)
	}
}

// restoreName sets *field to abr when *field is the narrowed form of abr.
func restoreName(field **string, abr *string) {
	if *field != nil && abr != nil && **field == char.NarrowASCII(*abr) {
		*field = abr
	}
}

// formatMachiazaNames returns the machiaza part of FormatAddress.
func formatMachiazaNames(sa *StructuredAddress) string {
	return FormatAddress(&StructuredAddress{KyotoSt: sa.KyotoSt, OazaCho: sa.OazaCho, Chome: sa.Chome, Koaza: sa.Koaza})
}

type StructuredAddress struct {
	Pref         *string `json:"pref"`
	County       *string `json:"county"`
	City         *string `json:"city"`
	Ward         *string `json:"ward"`
	KyotoSt      *string `json:"kyoto_st"`
	OazaCho      *string `json:"oaza_cho"`
	Chome        *string `json:"chome"`
	Koaza        *string `json:"koaza"`
	MachiazaDist *string `json:"machiaza_dist"`
	BlkNum       *string `json:"blk_num"`
	RsdtNum      *string `json:"rsdt_num"`
	RsdtNum2     *string `json:"rsdt_num2"`
	PrcNum1      *string `json:"prc_num1"`
	PrcNum2      *string `json:"prc_num2"`
	PrcNum3      *string `json:"prc_num3"`
}

// mergePtr copies src to dst if dst is nil and src is not nil.
func mergePtr(dst, src **string) {
	if *dst == nil && *src != nil {
		*dst = *src
	}
}

// MergeFrom copies non-nil fields from src to dst where dst fields are nil.
func (dst *StructuredAddress) MergeFrom(src *StructuredAddress) {
	mergePtr(&dst.Pref, &src.Pref)
	mergePtr(&dst.County, &src.County)
	mergePtr(&dst.City, &src.City)
	mergePtr(&dst.Ward, &src.Ward)
	mergePtr(&dst.KyotoSt, &src.KyotoSt)
	mergePtr(&dst.OazaCho, &src.OazaCho)
	mergePtr(&dst.Chome, &src.Chome)
	mergePtr(&dst.Koaza, &src.Koaza)
	mergePtr(&dst.MachiazaDist, &src.MachiazaDist)
	mergePtr(&dst.BlkNum, &src.BlkNum)
	mergePtr(&dst.RsdtNum, &src.RsdtNum)
	mergePtr(&dst.RsdtNum2, &src.RsdtNum2)
	mergePtr(&dst.PrcNum1, &src.PrcNum1)
	mergePtr(&dst.PrcNum2, &src.PrcNum2)
	mergePtr(&dst.PrcNum3, &src.PrcNum3)
}

// FormatAddress constructs formatted address from StructuredAddress components including numbers.
// MachiazaDist is a disambiguator for same-named machiaza (e.g. kana reading), not part of
// the address notation, so it is intentionally excluded here.
// A "-" is inserted wherever a digit-ending part would otherwise touch a digit-starting
// part (e.g. numeric koaza "111" + parcel "11" → "111-11", not "11111").
func FormatAddress(sa *StructuredAddress) string {
	w := addressWriter{}
	w.sb.Grow(256)

	// Build base address parts
	w.write(sa.Pref, "")
	w.write(sa.County, "")
	w.write(sa.City, "")
	w.write(sa.Ward, "")
	w.write(sa.KyotoSt, "")
	w.write(sa.OazaCho, "")
	w.write(sa.Chome, "")
	w.write(sa.Koaza, "")

	// Residential addresses (BlkNum, RsdtNum, RsdtNum2)
	w.write(sa.BlkNum, "")
	if hasValue(sa.BlkNum) {
		w.write(sa.RsdtNum, "-")
	} else {
		w.write(sa.RsdtNum, "")
	}
	w.write(sa.RsdtNum2, "-")

	// Parcel addresses (PrcNum1, PrcNum2, PrcNum3)
	w.write(sa.PrcNum1, "")
	w.write(sa.PrcNum2, "-")
	w.write(sa.PrcNum3, "-")

	return w.sb.String()
}

// addressWriter concatenates address parts, separating adjacent digits across parts.
type addressWriter struct {
	sb   strings.Builder
	last rune
}

func (w *addressWriter) write(ptr *string, prefix string) {
	if ptr == nil || *ptr == "" {
		return
	}
	s := *ptr
	first, _ := utf8.DecodeRuneInString(s)
	switch {
	case prefix != "":
		w.sb.WriteString(prefix)
	case char.IsDigit(w.last) && char.IsDigit(first):
		w.sb.WriteString("-")
	}
	w.sb.WriteString(s)
	w.last, _ = utf8.DecodeLastRuneInString(s)
}

func hasValue(ptr *string) bool {
	return ptr != nil && *ptr != ""
}

type ResultInfo struct {
	Count           int     `json:"count"`
	Limit           int     `json:"limit"`
	APIVersion      string  `json:"api_version"`
	DBVersion       string  `json:"db_version"`
	EnabledCategory string  `json:"enabled_category"`
	EnabledPref     string  `json:"enabled_pref"`
	DurationMs      float64 `json:"duration_ms,omitempty"` // Duration in milliseconds
}

// SetMeta fills the server/data metadata fields shared by all endpoints.
func (r *ResultInfo) SetMeta(apiVersion, dbVersion, enabledCategory, enabledPref string) {
	r.APIVersion = apiVersion
	r.DBVersion = dbVersion
	r.EnabledCategory = enabledCategory
	r.EnabledPref = enabledPref
}
