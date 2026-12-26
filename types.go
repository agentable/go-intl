package intl

// LocaleMatcher selects the ECMA-402 locale negotiation algorithm.
// The zero value selects [BestFit].
type LocaleMatcher string

const (
	// BestFit selects the CLDR language-distance best-fit locale matcher (default).
	BestFit LocaleMatcher = "best fit"
	// Lookup selects the RFC 4647 prefix-truncation lookup matcher.
	Lookup LocaleMatcher = "lookup"
)

// RangeSource identifies which endpoint contributed a part in FormatRangeToParts.
type RangeSource string

const (
	// StartRange marks a part belonging to the range start endpoint.
	StartRange RangeSource = "startRange"
	// Shared marks a part shared across both endpoints or the range separator.
	Shared RangeSource = "shared"
	// EndRange marks a part belonging to the range end endpoint.
	EndRange RangeSource = "endRange"
)
