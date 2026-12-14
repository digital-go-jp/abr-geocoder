package matching

import "github.com/digital-go-jp/abr-geocoder/abrg/internal/model"

// normalizeInput holds immutable input data for normalization.
// These values are set once at the start and never modified during processing.
type normalizeInput struct {
	NormalizedAddr string         // Basic-normalized input (comments removed, NFKC applied), also the user-facing form for unmatched extraction
	SearchAddr     parsedAddress  // Parsed search address (eliminates redundant parseSearchAddr calls)
	Pref           string         // Prefecture code filter, detected from the address when the query gives none
	QueryPref      string         // Prefecture code given in the query, which results stay within
	Limit          int            // Max results
	Category       model.Category // Requested category filter (all/basic/rsdtdsp/parcel)
	Form           addressForm    // What the way the address is written tells about its numbers
}

// addressForm is what the way an address is written tells about its numbers.
type addressForm struct {
	Type model.NormalizeCategory // Category type (residential/parcel/undetermined/unknown)
	// NumberBeforeBan is the number written directly before 番 or 番地 ("2" in 湊新田2番9号).
	// It is empty when the address writes none.
	NumberBeforeBan string
}

// normalizeState holds mutable state during normalization.
// These values may be updated as processing progresses.
type normalizeState struct {
	LgCode          string                // Local government code (may be detected/updated)
	MachiazaID      string                // Machiaza ID (may be detected/updated)
	BasicResults    []model.MatchedResult // Pre-detected or Levenshtein-matched results
	UsedLevenshtein bool                  // True if BasicResults came from Levenshtein search
	// SkipLevenshtein withholds the Levenshtein search from the remaining
	// steps, either because it has already run or because the caller wants the
	// address resolved without it. The search reads far more rows than an exact
	// lookup, so leaving it out is what makes an address that misses cheap.
	SkipLevenshtein bool
}

// normalizeContext combines input and state for normalization functions.
// Input fields are immutable.
// State fields may be modified during processing.
type normalizeContext struct {
	Input normalizeInput
	State normalizeState
}
