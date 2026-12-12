package matching

import (
	"context"
	"regexp"
	"strings"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/char"
	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
	"github.com/digital-go-jp/abr-geocoder/abrg/internal/transform"
)

// detectBasicResultsWithBasic detects basic-level results using NormalizeBasicNormalized output.
// The normalizedAddr should be from normalize.NormalizeBasicNormalized().
func (n *Impl) detectBasicResultsWithBasic(ctx context.Context, normalizedAddr, pref string, category model.Category) (string, string, []model.MatchedResult, error) {
	searchAddr, _, _ := strings.Cut(normalizedAddr, " ")

	// Apply variant kanji normalization (e.g., "沖繩" -> "沖縄", "ヶ/ケ" -> "ガ")
	searchAddr, _ = transform.StandardizeSpecialChars(searchAddr)

	// Detect and remove prefecture BEFORE TransformText (avoids "三重県" -> "3重県")
	searchAddr, pref = n.detectAndRemovePrefecture(searchAddr, pref)

	// Transform address to add colon separator (e.g., "吉祥寺本町1-1-10" -> "吉祥寺本町:1-1-10")
	searchAddrWithColon, _ := transform.TextForBasicNormalized(searchAddr)

	// の between numerals reads as a hyphen (5の3 is 5-3), but a town name may hold it (五之三町).
	// When the number reading finds no town, the name reading is looked up.
	selectedAddr, basicResults, err := n.detectBySearchAddr(ctx, searchAddrWithColon, pref, normalizedAddr, category)
	if err != nil || len(basicResults) > 0 {
		return pref, selectedAddr, basicResults, err
	}
	if strings.ContainsAny(searchAddr, "のノ") {
		if withNo, _ := transform.TextForBasicNormalizedKeepingNo(searchAddr); withNo != searchAddrWithColon {
			selectedAddr, basicResults, err := n.detectBySearchAddr(ctx, withNo, pref, normalizedAddr, category)
			if err != nil || len(basicResults) > 0 {
				return pref, selectedAddr, basicResults, err
			}
		}
	}

	// No match found
	return pref, searchAddrWithColon, nil, nil
}

// detectBySearchAddr looks up the town of searchAddrWithColon, the search address with its number boundary marked.
// It returns the search address the town was found with and the results, or no results when no town matches.
func (n *Impl) detectBySearchAddr(ctx context.Context, searchAddrWithColon, pref, normalizedAddr string, category model.Category) (string, []model.MatchedResult, error) {
	searchAddrBase, afterColon, hasColon := strings.Cut(searchAddrWithColon, ":")

	// The end of a town name may be cut off as a number.
	// The whole name is looked up first, so a town written in full matches exactly.
	if wholeName := wholeTownName(searchAddrBase, afterColon, normalizedAddr); wholeName != "" {
		basicResults, err := queryAddressResults(ctx, n.repo, wholeName, pref, normalizedAddr, lotQuery{category: category})
		if err != nil {
			return searchAddrWithColon, nil, err
		}
		if len(basicResults) > 0 {
			return wholeName, basicResults, nil
		}
	}

	// First try: search with base address (before colon)
	basicResults, modifiedSearchAddr, err := detectMachiaza(ctx, n.repo, searchAddrBase, pref, normalizedAddr, lotQuery{afterColon, category})
	if err != nil {
		return searchAddrWithColon, nil, err
	}
	if len(basicResults) > 0 {
		return selectSearchAddr(searchAddrWithColon, modifiedSearchAddr, hasColon), basicResults, nil
	}

	// Second try: if afterColon starts with a digit, try searching with chome included
	if hasColon && len(afterColon) > 0 && char.IsASCIIDigit(afterColon[0]) {
		basicResults, modifiedSearchAddr, err := detectMachiaza(ctx, n.repo, searchAddrWithColon, pref, normalizedAddr, lotQuery{category: category})
		if err != nil {
			return searchAddrWithColon, nil, err
		}
		if len(basicResults) > 0 {
			if modifiedSearchAddr != "" && strings.Contains(modifiedSearchAddr, "@") {
				return modifiedSearchAddr, basicResults, nil
			}
			return searchAddrWithColon, basicResults, nil
		}
	}

	return searchAddrWithColon, nil, nil
}

// numberedKoazaPattern matches a number between 第 and 号 as it stands after 丁目 in a search address.
// An arabic number loses 号 to AddColon (第22号 becomes 第-22),
// and a kanji number keeps it (第二十二号 becomes 第22号).
var numberedKoazaPattern = regexp.MustCompile(`^第(?:-(\d+)|\d+号)$`)

// wholeTownName returns the town name that base and afterColon spell when read as one name,
// or "" when afterColon can only be a number.
// A name is cut off as a number when it is written in katakana (立田町:ギロ),
// follows 丁目 (京町8@:横町),
// or is a number between 第 and 号 after 丁目 (山王前1@:第-22 for 山王前一丁目第２２号).
// 第22番地 leaves the same 第-22, so normalizedAddr tells whether the address writes 号.
func wholeTownName(base, afterColon, normalizedAddr string) string {
	if afterColon == "" {
		return ""
	}
	if !strings.ContainsAny(afterColon, "0123456789") {
		return base + afterColon
	}
	if !strings.HasSuffix(base, "@") {
		return ""
	}
	m := numberedKoazaPattern.FindStringSubmatch(afterColon)
	if m == nil {
		return ""
	}
	if m[1] == "" {
		return base + afterColon
	}
	if koaza := "第" + m[1] + "号"; strings.Contains(normalizedAddr, koaza) {
		return base + koaza
	}
	return ""
}

// selectSearchAddr chooses between searchAddrWithColon and modifiedSearchAddr.
// modifiedSearchAddr is preferred when it contains colon notation that DetectMachiaza found.
func selectSearchAddr(searchAddrWithColon, modifiedSearchAddr string, hasColon bool) string {
	if modifiedSearchAddr == "" || (!strings.Contains(modifiedSearchAddr, ":") && !strings.Contains(modifiedSearchAddr, "@")) {
		return searchAddrWithColon
	}
	// Use modifiedSearchAddr if original had no colon, or for sen-go pattern
	if !hasColon || transform.IsSenGoPattern(modifiedSearchAddr) {
		return modifiedSearchAddr
	}
	return searchAddrWithColon
}

// detectAndRemovePrefecture detects prefecture from address and updates pref if needed.
// Returns the address with prefecture removed and the updated pref code.
func (n *Impl) detectAndRemovePrefecture(searchAddr, pref string) (string, string) {
	needsPrefDetection := pref == model.All || pref == ""

	if prefCode := detectPrefectureCode(searchAddr); prefCode != "" {
		searchAddr = removePrefectureFromAddress(searchAddr, prefCode)
		if needsPrefDetection {
			pref = prefCode
		}
	} else if needsPrefDetection {
		// Try to detect from city name (e.g., "京都市下京区..." -> "26")
		if cityPrefCode := n.cityPrefixMap.lookup(searchAddr); cityPrefCode != "" {
			pref = cityPrefCode
		}
	}
	return searchAddr, pref
}

// detectLgCode detects lg_code from city+ward in the search address.
// Returns the lg_code if found in queryPref, empty string otherwise.
func (n *Impl) detectLgCode(searchAddr, queryPref string) string {
	if n.cityWardLgCodes == nil {
		return ""
	}

	cityEndIdx := n.cityBoundary.Find(searchAddr)
	if cityEndIdx <= 0 {
		return ""
	}

	cityWard := searchAddr[:cityEndIdx]
	if lgCode, ok := n.cityWardLgCodes[cityWard]; ok && model.InPref(lgCode, queryPref) {
		return lgCode
	}

	return ""
}
