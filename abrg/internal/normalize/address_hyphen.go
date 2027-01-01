package normalize

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/char"
)

// =============================================================================
// Regex Patterns for Address Number Conversion
// =============================================================================

// -----------------------------------------------------------------------------
// Ban (番) patterns - block numbers
// -----------------------------------------------------------------------------

var (
	// banGaiWithBuilding handles: N番街 M号棟 -> N番街 M号棟 (keep)
	banGaiWithBuilding = regexp.MustCompile(`(\d+番街)\s*(\d+(?:号|棟))`)
	// banGai handles: N番街 -> N番街 (keep as is)
	banGai = regexp.MustCompile(`(\d+)番街`)
	// banSakiNotEnd handles: N番先+text -> N番先 text
	banSakiNotEnd = regexp.MustCompile(`(\d+番先)([^\s])`)
	// banGoWithAlphanumeric handles: N番M-[alphanumeric]号 -> N-M -[alphanumeric]
	banGoWithAlphanumeric = regexp.MustCompile(`(\d+)番(\d+)(-[A-Za-z][A-Za-z0-9]*)号`)
	// banGoShitsu handles: N番M-P号室 -> N-M -P号室
	banGoShitsu = regexp.MustCompile(`(\d+)番(\d+)-(\d+)号室`)
	// banGoSpace handles: N番M号+space -> N-M (keep space)
	banGoSpace = regexp.MustCompile(`(\d+)番(\d+(?:-\d+)*)号\s`)
	// banGoWithBuilding handles: N番M号+building -> N-M building
	banGoWithBuilding = regexp.MustCompile(`(\d+)番(\d+(?:-\d+)*)号([^\d\s])`)
	// banGoWithRoomNum handles: N番M号+room -> N-M room
	banGoWithRoomNum = regexp.MustCompile(`(\d+)番(\d+(?:-\d+)*)号(\d)`)
	// banNo handles: N番の/ノM -> N-M
	banNo = regexp.MustCompile(`(\d+)番[のノ](\d+)`)
	// banNoBuilding handles: N番の/ノM+building -> N-M building
	banNoBuilding = regexp.MustCompile(`(\d+)番[のノ](\d+)(` + buildingStart + `)`)
	// banNoGo handles: N番MのO号 -> N-M-O
	banNoGo = regexp.MustCompile(`(\d+)番(\d+)[のノ](\d+)号`)
	// banTou handles: N番M棟 -> N M棟
	banTou = regexp.MustCompile(`(\d+)番(\d+)棟`)
	// banWithHyphenBuilding handles: N番M-P[building] -> N-M-P [building].
	banWithHyphenBuilding = regexp.MustCompile(`(\d+)番(\d+)((?:-\d+)+)(` + buildingStart + `)`)
	// banWithHyphenNumeric handles: N番M-[numeric] -> N-M-[numeric]
	banWithHyphenNumeric = regexp.MustCompile(`(\d+)番(\d+)(-\d+)`)
	// banWithHyphenAlphanumeric handles: N番M-[alphanumeric] -> N-M -[alphanumeric]
	banWithHyphenAlphanumeric = regexp.MustCompile(`(\d+)番(\d+)(-[A-Za-z][A-Za-z0-9]*)`)
	// banWithBuilding handles: N番M[building] -> N-M [building]
	banWithBuilding = regexp.MustCompile(`(\d+)番(\d+)([^\d\s-].*)`)
	// ban handles: N番M -> N-M (basic pattern)
	ban = regexp.MustCompile(`(\d+)番(\d+)`)
	// banOnly handles: N番 (at end) -> N
	banOnly = regexp.MustCompile(`(\d+)番$`)
	// banBuilding handles: N番+non-address-char -> N
	banBuilding = regexp.MustCompile(`(\d+)番([^\d` + banKeepChars + `])`)
	// banHyphen handles: N番-M -> N-M (without 号)
	banHyphen = regexp.MustCompile(`(\d+)番-(\d+)`)
)

// -----------------------------------------------------------------------------
// Banchi (番地) patterns - lot numbers
// -----------------------------------------------------------------------------

var (
	// banchiGoTou handles incorrect format: N番地M号棟 -> N M号棟
	banchiGoTou = regexp.MustCompile(`(\d+)番地(\d+)号棟`)
	// banchiTou handles: N番地M棟 -> N M棟
	banchiTou = regexp.MustCompile(`(\d+)番地(\d+)棟`)
	// banGoSpelling matches the other spellings of N番M号:
	// N番地M号, N番地のM号, N番地-M号, N番-M号, and each with M-P for M.
	banGoSpelling = regexp.MustCompile(`(\d+)番(?:地[のノ-]?|-)(\d+(?:-\d+)?)号`)
	// noBeforeRoom matches の before a room or floor number that follows N番M号 or N-M.
	// The number after の is not part of the address number.
	noBeforeRoom = regexp.MustCompile(`(\d+番\d+(?:-\d+)*号|\d+-\d+) ?[のノ](\d+(?:号室|階|[Ff](?:$|[^A-Za-z])))`)
	// banNumberEnd matches text that ends in N番.
	banNumberEnd = regexp.MustCompile(`\d番$`)
	// banchiNo handles: N番地の/ノM -> N-M
	banchiNo = regexp.MustCompile(`(\d+)番地[のノ](\d+)`)
	// banchiNoBuilding handles: N番地の/ノM+building -> N-M building
	banchiNoBuilding = regexp.MustCompile(`(\d+)番地[のノ](\d+)(` + buildingStart + `)`)
	// banchiHyphen handles: N番地-M -> N-M (without 号)
	banchiHyphen = regexp.MustCompile(`(\d+)番地-(\d+)`)
	// banchiWithHyphenNumeric handles: N番地M-P -> N-M-P
	banchiWithHyphenNumeric = regexp.MustCompile(`(\d+)番地(\d+)(-\d+)`)
	// banchiEnd handles: N番地M at the end, or before the space that sets
	// off a floor or room (9番地15 -1F) -> N-M
	banchiEnd = regexp.MustCompile(`(\d+)番地(\d+)( |$)`)
	// banchiBuilding handles: N番地M+building -> N-M building. A hyphen
	// before the building stays with it (11番地2-ビル -> 11-2 -ビル).
	banchiBuilding = regexp.MustCompile(`(\d+)番地(\d+)([^\d\s])`)
	// banchiSakiNotEnd handles: N番地先+text -> N番地先 text
	banchiSakiNotEnd = regexp.MustCompile(`(\d+番地先)([^\s])`)
	// banchiSingleEnd handles: N番地 (at end) -> N
	banchiSingleEnd = regexp.MustCompile(`(\d+)番地$`)
	// banchiSingleNotEnd handles: N番地+non-digit -> N non-digit
	banchiSingleNotEnd = regexp.MustCompile(`(\d+)番地([^\d-先])`)
	// banchiBranchWithNo handles: N番地の/ノX -> N-X, where X is one character
	// of branchChars. A run of kana or kanji opens a name, so the character
	// after X has to be neither.
	banchiBranchWithNo = regexp.MustCompile(`(\d+)番地[のノ]([` + branchChars + `])([^` + branchChars + `ー一-龯]|$)`)
	// banchiBranchEnd handles: N番地X (at end) -> N-X, same single character.
	banchiBranchEnd = regexp.MustCompile(`(\d+)番地([` + branchChars + `])$`)
)

// buildingStart matches the first character of a building name after a number.
// It is a non-ASCII character other than a unit marker,
// so 9室, 9A室 and 9番館 stay with the number they belong to.
const buildingStart = `[^\x00-\x7F室号階棟番館]`

// branchChars are the characters ABR writes a parcel branch number in: the
// iroha, which an address spells in either kana at this point in the pipeline,
// and the 十干十二支 that stand in the same position.
const branchChars = `ぁ-んァ-ヶ甲乙丙丁戊己庚辛壬癸子丑寅卯夘辰巳午未申酉戌亥`

// japaneseChars is the character class of the kana and kanji that may follow a number,
// as an address suffix (丁目, 番) or as the start of a building name.
const japaneseChars = `ァ-ヶぁ-ん一-龯`

// -----------------------------------------------------------------------------
// Bancho (番町) patterns - town names ending with 番町
// -----------------------------------------------------------------------------

var (
	// bancho handles: 番町N+building -> 番町N building
	bancho = regexp.MustCompile(`(番町)(\d+)([^\d\s-` + banchoKeepChars + `])`)
	// banchoHyphenBuilding handles: 番町N-M+building -> 番町N-M building
	banchoHyphenBuilding = regexp.MustCompile(`(番町\d+-\d+)([^\d\s-号])`)
	// banchoBanchi handles: N番町M番地O -> N番町M-O
	banchoBanchi = regexp.MustCompile(`(\d+番町)(\d+)番地(\d+)`)
	// banchoBanGo handles: 番町N番M号 -> 番町N-M
	banchoBanGo = regexp.MustCompile(`(番町)(\d+)番(\d+)号`)
	// banchoBanWithNumber handles: 番町N番M -> 番町N-M
	banchoBanWithNumber = regexp.MustCompile(`(番町)(\d+)番(\d+)`)
	// banchoBanOnly handles: 番町N番+non-digit -> 番町N+non-digit
	banchoBanOnly = regexp.MustCompile(`(番町)(\d+)番([^\d])`)
	// banchoBanEnd handles: 番町N番 (at end) -> 番町N
	banchoBanEnd = regexp.MustCompile(`(番町)(\d+)番$`)
)

// -----------------------------------------------------------------------------
// Chome (丁目) patterns - district sub-sections
// -----------------------------------------------------------------------------

var (
	// chome handles: 丁目N番 (at end) -> 丁目N
	chome = regexp.MustCompile(`(丁目)(\d+)番$`)
	// chomeNotEnd handles: 丁目N番+non-address-char -> 丁目N
	chomeNotEnd = regexp.MustCompile(`(丁目)(\d+)番([^\d` + chomeBanKeepChars + `])`)
)

// -----------------------------------------------------------------------------
// Building/Room/Floor patterns
// -----------------------------------------------------------------------------

var (
	// gochi handles: N号地M -> N号地M (keep, add space if needed)
	gochi = regexp.MustCompile(`(\d+号地)(\d*)`)
	// roomNumber handles: N-N-M室 -> N-N -M室
	roomNumber = regexp.MustCompile(`(\d+(?:-\d+)+)-(\d+室)`)
	// floorNumber handles: N-N-MF/階 -> N-N -MF/階
	floorNumber = regexp.MustCompile(`(\d+(?:-\d+)*)-(\d+(?:F|階))`)
)

// -----------------------------------------------------------------------------
// Utility patterns
// -----------------------------------------------------------------------------

var (
	// firstArabic finds first N-N(-N)* pattern
	firstArabic = regexp.MustCompile(`([\d]+(?:-[\d]+)+)`)
	// spaceBeforeNo handles: space+の/ノ+digit
	spaceBeforeNo = regexp.MustCompile(` [のノ](\d+)`)
	// trailingGo handles: N-M...N号 (trailing 号)
	trailingGo = regexp.MustCompile(`(\d+-\d+(?:-\d+)*\d+)号$`)
	// numberBeforeJapanese handles: digit+Japanese-char
	numberBeforeJapanese = regexp.MustCompile(`(\d)([` + japaneseChars + `])`)
	// lotBeforeJapanese handles: a number at the start, with or without a hyphen before it, that runs into a Japanese-char
	lotBeforeJapanese = regexp.MustCompile(`^-?\d+[` + japaneseChars + `]`)
)

// -----------------------------------------------------------------------------
// の/ノ patterns - for の-digit sequences
// -----------------------------------------------------------------------------

var (
	// digitNoDigitGo handles: digit+の/ノ+digit+号+non-digit
	// Groups: $1=digit, $2=の/ノ, $3=digits, $4=non-digit
	digitNoDigitGo = regexp.MustCompile(`(\d)([のノ])(\d+)号([^\d\s])`)
	// digitNoDigitGoEnd handles: digit+の/ノ+digit+号 (at end or space)
	// Groups: $1=digit, $2=の/ノ, $3=digits, $4=space/end
	digitNoDigitGoEnd = regexp.MustCompile(`(\d)([のノ])(\d+)号([\s]|$)`)
	// digitNoDigit handles: digit+の/ノ+digit+non-digit
	// Groups: $1=digit, $2=の/ノ, $3=digits, $4=non-digit
	digitNoDigit = regexp.MustCompile(`(\d)([のノ])(\d+)([^\d\s` + noDigitKeepChars + `])`)
	// digitNoDigitEnd handles: digit+の/ノ+digit (at end or space)
	// Groups: $1=digit, $2=の/ノ, $3=digits, $4=space/end
	digitNoDigitEnd = regexp.MustCompile(`(\d)([のノ])(\d+)([\s]|$)`)
)

// -----------------------------------------------------------------------------
// Address token vocabulary
// -----------------------------------------------------------------------------
//
// Six sets answer variants of "does this character or word continue the
// address, or start a building name?". They are deliberately not the same set,
// so adding a suffix means picking the right one:
//
//   - noSpaceComponents / addressComponents — whole words, consulted after a
//     number has already been recognized, to decide whether to split.
//   - addressMarkers — whole words, consulted before any conversion, to decide
//     whether hyphen conversion is worth attempting at all.
//   - the four *KeepChars below — single characters, spliced into a negated
//     regex class, to decide where one specific rule stops.

// noSpaceComponents lists strings that should not have space separation after numbers.
var noSpaceComponents = []string{
	"街区", "丁目", "番地", "番", "号", "線", "地割", "分区", "基線", "条",
}

// addressComponents lists valid address component markers for addSpaceAfterNumberBeforeJapanese.
var addressComponents = []string{
	"丁目", "番地", "番丁", "番内", "番", "号", "棟", "階", "室", "線", "地割", "区", "街区", "条",
	"基線", "分区", "基北", "基南", "の通", "番通", "町内会", "林班", "字", "丁", "ノ町", "の町",
	"部", "本通", "本松", "本杉", "本柳", "本木", "の部", "ノ部", "の坪", "ノ坪", "ケ村", "ヶ村", "か村", "カ村",
}

const (
	// banKeepChars follow N番 without starting a building name, so 番 stays.
	banKeepChars = "街館先屋戸町地耕ケ川通丁内"
	// banchoKeepChars follow 番町N without starting a building name.
	banchoKeepChars = "号F街階丁"
	// chomeBanKeepChars follow 丁目N番 without starting a building name.
	chomeBanKeepChars = "の街先屋戸地"
	// noDigitKeepChars follow Nの/ノM as part of the same token, so no space
	// is inserted and the の/ノ is left alone.
	noDigitKeepChars = "号町丁"
)

// =============================================================================
// Functions
// =============================================================================

func hasASCIIDigit(s string) bool {
	for i := 0; i < len(s); i++ {
		if char.IsASCIIDigit(s[i]) {
			return true
		}
	}
	return false
}

// addressMarkers lists the Japanese address markers that make hyphen
// conversion worthwhile. 丁目 is matched as a whole so that a bare 丁 does
// not count as a marker.
var addressMarkers = [...]string{"番", "号", "の", "ノ", "室", "階", "棟", "町", "丁目"}

// markersByLeadByte indexes addressMarkers by their first UTF-8 byte so the
// scan can reject most positions with a single table lookup.
var markersByLeadByte = func() (idx [256][]string) {
	for _, m := range addressMarkers {
		idx[m[0]] = append(idx[m[0]], m)
	}
	return idx
}()

// scanAddressMarkers scans the string once and returns whether any Japanese
// address marker is found and whether a floor pattern (digit followed by 'F') is found.
func scanAddressMarkers(s string) (hasMarker, hasFloor bool) {
	prevDigit := false
	for i := 0; i < len(s); i++ {
		b := s[i]
		// Check for 'F' preceded by digit (floor pattern like "5F")
		if b == 'F' && prevDigit {
			hasFloor = true
			if hasMarker {
				return
			}
		}
		prevDigit = char.IsASCIIDigit(b)

		if !hasMarker {
			for _, m := range markersByLeadByte[b] {
				if strings.HasPrefix(s[i:], m) {
					hasMarker = true
					break
				}
			}
			if hasMarker && hasFloor {
				return
			}
		}
	}
	return
}

// roomFloorRules split room/floor suffixes (e.g., 17-10-202室 → 17-10 -202室,
// 2-2-5-1F → 2-2-5 -1F).
var roomFloorRules = []ReplaceRule{
	{roomNumber, "${1} -${2}"},
	{floorNumber, "${1} -${2}"},
}

// illegalBanchiRules handle incorrect 番地 formats.
// Only the first matching rule applies, and it stops further processing.
var illegalBanchiRules = []ReplaceRule{
	{banchiGoTou, "${1} ${2}号棟"}, // N番地M号棟 → N M号棟
	{banchiTou, "${1} ${2}棟"},    // N番地M棟 → N M棟 (e.g., 1番地1棟301号 → 1 1棟301号)
}

// banchiRules convert 番地 lot numbers to hyphens.
var banchiRules = []ReplaceRule{
	{banchiNoBuilding, "${1}-${2} ${3}"},       // N番地の/ノM+建物名 → N-M 建物名
	{banchiNo, "${1}-${2}"},                    // N番地の/ノM → N-M
	{banchiBranchWithNo, "${1}-${2}${3}"},      // N番地の/ノX（枝番1文字） → N-X
	{banchiBranchEnd, "${1}-${2}"},             // N番地X（枝番1文字・末尾） → N-X
	{banchiHyphen, "${1}-${2}"},                // N番地-M → N-M (号なし)
	{banchiWithHyphenNumeric, "${1}-${2}${3}"}, // N番地M-P → N-M-P
	{banchiBuilding, "${1}-${2} ${3}"},         // N番地M+建物名 → N-M 建物名
	{banchiEnd, "${1}-${2}${3}"},               // N番地M (末尾・空白の前) → N-M
	{banchiSakiNotEnd, "${1} ${2}"},            // N番地先+後続文字 → N番地先 後続文字 (add space for building separation)
	{banchiSingleEnd, "${1}"},                  // N番地（末尾） → N
	{banchiSingleNotEnd, "${1} ${2}"},          // N番地（末尾ではない） → N 後続文字
}

// banHyphenRules convert N番-M forms (e.g., 1番-2 → 1-2).
var banHyphenRules = []ReplaceRule{
	{banHyphen, "${1}-${2}"},
}

func processBanchi(s string) string {
	if strings.Contains(s, "番地") {
		s = applyRules(s, banchiRules)
	}
	if strings.Contains(s, "番-") {
		s = applyRules(s, banHyphenRules)
	}
	return s
}

// banchoRules convert numbers following 番町 town names (e.g., 一番町9番8号 →
// 一番町9-8, 番町9-10パークコート → 番町9-10 パークコート).
var banchoRules = []ReplaceRule{
	{banchoBanchi, "${1}${2}-${3}"},        // N番町M番地O → N番町M-O
	{banchoBanGo, "${1}${2}-${3}"},         // 番町N番M号 → 番町N-M
	{banchoBanWithNumber, "${1}${2}-${3}"}, // 番町N番M → 番町N-M
	{banchoBanOnly, "${1}${2}${3}"},        // 番町N番[non-digit] → 番町N[non-digit]
	{banchoBanEnd, "${1}${2}"},             // 番町N番 (at end) → 番町N
	{banchoHyphenBuilding, "${1} ${2}"},    // 番町N-M[building] → 番町N-M [building]
}

// respellBanGo rewrites the other spellings of N番M号 to N番M号.
func respellBanGo(s string) string {
	var b strings.Builder
	last := 0
	for _, m := range banGoSpelling.FindAllStringSubmatchIndex(s, -1) {
		// A number that follows another N番 is not a block number, and M号棟 names a building.
		if banNumberEnd.MatchString(s[:m[0]]) || strings.HasPrefix(s[m[1]:], "棟") {
			continue
		}
		b.WriteString(s[last:m[0]])
		b.WriteString(s[m[2]:m[3]] + "番" + s[m[4]:m[5]] + "号")
		last = m[1]
	}
	if last == 0 {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}

// AddressNumbersToHyphen converts address number patterns (番地, 番, 号) to hyphenated format.
func AddressNumbersToHyphen(s string) (string, bool) {
	original := s

	// Fast early return checks
	if !hasASCIIDigit(s) {
		return s, false
	}
	// Single scan for both address markers and floor pattern
	hasMarker, hasFloor := scanAddressMarkers(s)
	if !hasMarker && !hasFloor {
		return s, false
	}

	// N番地M号 and its variants are N番M号 in another spelling, so they take the rules of N番M号.
	if strings.Contains(s, "番") && strings.Contains(s, "号") {
		s = respellBanGo(s)
	}

	if strings.Contains(s, "の") || strings.Contains(s, "ノ") {
		s = noBeforeRoom.ReplaceAllString(s, "${1} ${2}")
	}

	// N番M with a 号 or 棟 suffix is handled by the dedicated rules below, so
	// the plain N番M rules must not fire. Decided before any phase can
	// rewrite the suffix away.
	plainBan := !hasBanNumberSuffix(s, "号") && !hasBanNumberSuffix(s, "棟")

	// Phase 1: Preprocess room/floor patterns
	if strings.Contains(s, "室") || strings.Contains(s, "F") || strings.Contains(s, "階") {
		s = applyRules(s, roomFloorRules)
	}

	// Phase 2: Handle illegal banchi patterns (early return)
	if strings.Contains(s, "番地") {
		if result, done := ApplyFirstMatch(s, illegalBanchiRules); done {
			return result, result != original
		}
	}

	// Phase 3-5: Process banchi/bancho/ban patterns (only if 番 exists)
	if strings.Contains(s, "番") {
		s = processBanchi(s)
		if strings.Contains(s, "番町") {
			s = applyRules(s, banchoRules)
		}
		s = processBan(s, plainBan)
	}

	// Phase 6: Process の/ノ patterns (applies regardless of 番)
	s = processNoPatterns(s)

	// Phase 7: Process go patterns and postfix
	if strings.Contains(s, "号") || strings.Contains(s, "番町") {
		s = applyRules(s, goAndPostfixRules)
	}

	return s, s != original
}

// banGoRules convert N番M号 forms. banNoGo must come first so N番MのO号 is
// handled before the plain 番/号 rules.
var banGoRules = []ReplaceRule{
	{banNoGo, "${1}-${2}-${3}"}, // N番MのO号 → N-M-O
	{banGoWithAlphanumeric, "${1}-${2} ${3}"},
	{banGoShitsu, "${1}-${2} -${3}号室"},
	{banGoWithBuilding, "${1}-${2} ${3}"}, // N番M号+建物名 → N-M 建物名
	{banGoWithRoomNum, "${1}-${2} ${3}"},  // N番M号+部屋番号 → N-M 部屋番号
	{banGoSpace, "${1}-${2} "},            // N番M号+スペース → N-M (スペース保持)
}

// replaceBanGoEnd replaces "N番M号" at end of string with "N-M". It scans by
// hand because the equivalent regex is the most expensive one in this file.
func replaceBanGoEnd(s string) string {
	// Must end with 号
	if !strings.HasSuffix(s, "号") {
		return s
	}

	// Find 番 position
	banIdx := strings.LastIndex(s, "番")
	if banIdx < 1 {
		return s
	}

	// Check digit before 番
	if !char.IsASCIIDigit(s[banIdx-1]) {
		return s
	}

	// Get the part between 番 and 号
	goIdx := len(s) - len("号")
	between := s[banIdx+len("番") : goIdx]

	// Validate: must be digits optionally with hyphens (e.g., "5", "5-3", "5-3-1")
	if len(between) == 0 || !char.IsASCIIDigit(between[0]) {
		return s
	}
	for i := 1; i < len(between); i++ {
		if !char.IsASCIIDigit(between[i]) && between[i] != '-' {
			return s
		}
	}

	return s[:banIdx] + "-" + between
}

// processBanGai splits a N番街 sequence from a following building name, or
// marks the 番街 boundary with a space when the sequence follows a digit.
func processBanGai(s string) string {
	if next := banGaiWithBuilding.ReplaceAllString(s, "${1} ${2}"); next != s {
		return next
	}
	loc := banGai.FindStringIndex(s)
	if loc != nil && loc[0] > 0 && char.IsASCIIDigit(s[loc[0]-1]) {
		return banGai.ReplaceAllString(s, "${1}番街 ")
	}
	return s
}

// processBan converts 番 forms.
// plainBan enables the rules for N番M without a 号 or 棟 suffix.
// See AddressNumbersToHyphen for how it is decided.
func processBan(s string, plainBan bool) string {
	// N番街, N番先 patterns - must come first (番屋敷, 番戸, 番館 are kept as-is by banBuilding exclusion)
	if strings.Contains(s, "番街") {
		s = processBanGai(s)
	}
	if strings.Contains(s, "番先") {
		s = banSakiNotEnd.ReplaceAllString(s, "${1} ${2}")
	}

	// N番M棟 patterns (building patterns)
	if strings.Contains(s, "棟") {
		s = banTou.ReplaceAllString(s, "${1} ${2}棟")
	}

	// N番N号 patterns with 号
	if strings.Contains(s, "号") {
		s = applyRules(s, banGoRules)
		s = replaceBanGoEnd(s) // N番M号 (末尾) → N-M
	}

	// N番の/ノN patterns
	if strings.Contains(s, "番の") || strings.Contains(s, "番ノ") {
		s = banNoBuilding.ReplaceAllString(s, "${1}-${2} ${3}")
		s = banNo.ReplaceAllString(s, "${1}-${2}")
	}

	// Handle chome pattern (丁目N番 → 丁目N)
	if strings.Contains(s, "丁目") {
		s = chome.ReplaceAllString(s, "${1}${2}")
		s = chomeNotEnd.ReplaceAllString(s, "${1}${2} ${3}")
	}

	if plainBan {
		if strings.Contains(s, "-") {
			s = banWithHyphenBuilding.ReplaceAllString(s, "${1}-${2}${3} ${4}")
			s = banWithHyphenNumeric.ReplaceAllString(s, "${1}-${2}${3}")
			s = banWithHyphenAlphanumeric.ReplaceAllString(s, "${1}-${2} ${3}")
		}
		s = banWithBuilding.ReplaceAllString(s, "${1}-${2} ${3}")
		s = ban.ReplaceAllString(s, "${1}-${2}")
	}

	// N番 pattern (just 番 at end)
	if strings.HasSuffix(s, "番") {
		s = banOnly.ReplaceAllString(s, "${1}")
	}
	s = banBuilding.ReplaceAllString(s, "${1} ${2}")

	return s
}

func processNoPatterns(s string) string {
	// Every rule below needs の or ノ immediately followed by a digit.
	if !hasNoBeforeDigit(s) {
		return s
	}

	// のN and ノN patterns
	// These patterns convert "番地の2" → "番地-2" but cause issues with:
	// 1. Place names ending with ノ (e.g., "アケボノ1丁目" → "アケボ-1丁目")
	// 2. Hokkaido koaza names with ノN (e.g., "南大沼ノ1" is registered as-is in DB)
	// Only apply conversion if preceded by a number (e.g., "7の2", "20の6号")
	// Remove space before の/ノ followed by digit (restore original format)
	s = spaceBeforeNo.ReplaceAllStringFunc(s, func(m string) string {
		// m is " の1" or " ノ1" - remove the leading space
		return m[1:] // skip the space
	})
	// Convert のN号/ノN号 and のN/ノN only when preceded by a digit
	// This handles cases like "7の2" → "7-2" but avoids "アケボノ1" → "アケボ-1"
	return applyRules(s, noAfterDigitRules)
}

// hasNoBeforeDigit reports whether the string contains の or ノ directly
// followed by an ASCII digit. Both are 3 bytes in UTF-8.
func hasNoBeforeDigit(s string) bool {
	for i := 0; i+3 < len(s); i++ {
		if !char.IsASCIIDigit(s[i+3]) {
			continue
		}
		if strings.HasPrefix(s[i:], "の") || strings.HasPrefix(s[i:], "ノ") {
			return true
		}
	}
	return false
}

// noAfterDigitRules convert のN/ノN patterns preceded by a digit.
var noAfterDigitRules = []ReplaceRule{
	{digitNoDigitGo, "${1}-${3} ${4}"},   // Nの/ノM号X → N-M X (remove 号, add space before non-digit)
	{digitNoDigitGoEnd, "${1}-${3}${4}"}, // Nの/ノM号 at end/space → N-M (remove 号, preserve trailing)
	{digitNoDigit, "${1}-${3} ${4}"},     // Nの/ノMX → N-M X (add space before non-digit)
	{digitNoDigitEnd, "${1}-${3}${4}"},   // Nの/ノM at end → N-M
}

// hasBanNumberSuffix reports whether s holds "digit + 番 + digit groups + suffix",
// such as 7番14号 or 7番14棟. Only digit groups may sit between 番 and the
// suffix, so that a building name ending in the suffix (7番14コーポ303号,
// 7番14コーポ3棟) is not taken for the pattern.
func hasBanNumberSuffix(s, suffix string) bool {
	idx := strings.Index(s, suffix)
	if idx < 1 {
		return false
	}

	banIdx := strings.LastIndex(s[:idx], "番")
	if banIdx < 1 {
		return false
	}

	lastRune, _ := utf8.DecodeLastRuneInString(s[:banIdx])
	if !char.IsASCIIDigit(lastRune) {
		return false
	}

	return isDigitGroups(s[banIdx+len("番") : idx])
}

// isDigitGroups reports whether s is ASCII digit runs joined by single hyphens, such as "14" or "2-3-4".
func isDigitGroups(s string) bool {
	if s == "" {
		return false
	}
	for group := range strings.SplitSeq(s, "-") {
		if group == "" || strings.TrimFunc(group, char.IsASCIIDigit) != "" {
			return false
		}
	}
	return true
}

// goAndPostfixRules run after the main conversion passes.
var goAndPostfixRules = []ReplaceRule{
	{trailingGo, "${1}"},      // remove trailing 号 for hyphenated address patterns
	{gochi, "${1}${2}"},       // 号地 pattern
	{bancho, "${1}${2} ${3}"}, // ○番町 followed by building name
}

// addSpaceAfterFirstArabicNumber adds a space after the first occurrence of arabic number-hyphen pattern (e.g., 1-2-3).
// This is used to split the address into base address and building name/room number.
func addSpaceAfterFirstArabicNumber(s string) (string, bool) {
	original := s

	// Find first occurrence of N-N(-N)* pattern
	loc := firstArabic.FindStringIndex(s)
	if loc == nil {
		return s, false
	}

	// Check if followed by an address component that should not be separated
	// e.g., "11-2街区" should stay as-is, not become "11-2 街区"
	if loc[1] < len(s) {
		afterMatch := s[loc[1]:]
		for _, comp := range noSpaceComponents {
			if len(afterMatch) >= len(comp) && afterMatch[:len(comp)] == comp {
				// Don't add space before these components
				return s, false
			}
		}
	}

	// Add space after the matched pattern if not already present
	if loc[1] < len(s) && s[loc[1]] != ' ' {
		s = s[:loc[1]] + " " + s[loc[1]:]
	}

	return s, s != original
}

// addSpaceAfterNumberBeforeJapanese adds a space after a number when it's
// followed by Japanese text, unless the text continues the same address token
// (see SameAddressToken). The scan stops at the first kept token.
// It starts after a leading 丁目 when a lot number follows the 丁目 and runs into Japanese text,
// so a chome written in arabic numerals gives the same result as one written in kanji
// (3丁目235エクセル becomes 3丁目235 エクセル).
func addSpaceAfterNumberBeforeJapanese(s string) (string, bool) {
	original := s

	from := 0
	if matches := numberBeforeJapanese.FindStringSubmatchIndex(s); matches != nil && strings.HasPrefix(s[matches[3]:], "丁目") {
		lotStart := matches[3] + len("丁目")
		if lotBeforeJapanese.MatchString(s[lotStart:]) {
			from = lotStart
		}
	}

	for {
		matches := numberBeforeJapanese.FindStringSubmatchIndex(s[from:])
		if matches == nil {
			break
		}
		numberEnd := from + matches[3]
		if SameAddressToken(s[numberEnd:]) {
			break
		}
		// Add space between number and Japanese text
		s = s[:numberEnd] + " " + s[numberEnd:]
	}

	return s, s != original
}

// SameAddressToken reports whether the Japanese text right after a number continues the same address token (3丁目, 5番地, 2階).
// Such a number is not split from the text.
func SameAddressToken(after string) bool {
	return startsWithAddressComponent(after) || isNoParticleBlock(after) || isKanjiDigitChome(after)
}

// startsWithAddressComponent matches suffixes like 丁目/番地/号 that attach
// directly to the preceding number.
func startsWithAddressComponent(after string) bool {
	for _, comp := range addressComponents {
		if strings.HasPrefix(after, comp) {
			return true
		}
	}
	return false
}

// isNoParticleBlock matches の/ノ used as a block-number separator
// ("本町6の1丁目") or a trailing Nの/Nノ koaza as used in Ishikawa
// ("金沢市天池町1ノ").
func isNoParticleBlock(after string) bool {
	first, size := utf8.DecodeRuneInString(after)
	if first != 'の' && first != 'ノ' {
		return false
	}
	if len(after) == size {
		return true
	}
	second, _ := utf8.DecodeRuneInString(after[size:])
	return char.IsASCIIDigit(second)
}

// isKanjiDigitChome matches kanji+digit sequences that lead into 丁目, as in
// Hokkaido Nakashibetsu-style addresses ("中標津町東1北2丁目"), where
// digit+kanji+digit+丁目 forms a single location identifier.
func isKanjiDigitChome(after string) bool {
	first, size := utf8.DecodeRuneInString(after)
	// CJK Unified Ideographs range
	if first < 0x4E00 || first > 0x9FFF {
		return false
	}
	second, _ := utf8.DecodeRuneInString(after[size:])
	return char.IsASCIIDigit(second) && strings.Contains(after, "丁目")
}
