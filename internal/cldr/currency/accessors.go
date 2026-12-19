// Hand-written accessor layer for the currency domain. It exposes fraction
// metadata, localized names, and the narrow supported-code index over lazily
// decoded embedded blobs.

package currency

// FormatFor returns a currency's explicit formatting overrides in this locale.
// The sparse format blob decodes independently of names and fraction metadata.
func FormatFor(loc Locale, code string) Format {
	formatsOnce.Do(loadFormats)
	return formats[loc][code]
}

// Digits returns the fraction-digit metadata for a currency code, falling back
// to the "DEFAULT" entry when the code is unknown.
func Digits(code string) Data {
	fractionOnce.Do(loadFractions)
	if data, ok := fractions[code]; ok {
		return data
	}
	return fractions["DEFAULT"]
}

// DisplayName returns the localized display name for a (code, plural) pair,
// falling back to the "other" plural form. An empty plural is treated as
// "other".
func DisplayName(loc Locale, code, plural string) string {
	names := localeNames(loc, code)
	if idx := pluralIndex(plural); idx >= 0 {
		if name := names.display[idx]; name != "" {
			return name
		}
	}
	return names.display[pluralOther]
}

// CanonicalName returns the canonical currency name for a code, falling back to
// the "other" then "one" display forms.
func CanonicalName(loc Locale, code string) string {
	names := localeNames(loc, code)
	if names.canonical != "" {
		return names.canonical
	}
	if name := names.display[pluralOther]; name != "" {
		return name
	}
	return names.display[pluralOne]
}

// Symbol returns the standard localized currency symbol for a code.
func Symbol(loc Locale, code string) string {
	return localeNames(loc, code).symbol
}

// NarrowSymbol returns the narrow currency symbol for a code, falling back to the
// standard symbol when CLDR has no narrow form.
func NarrowSymbol(loc Locale, code string) string {
	names := localeNames(loc, code)
	if names.narrow != "" {
		return names.narrow
	}
	return names.symbol
}

// SupportedCodes returns the supported ISO 4217 currency codes in sorted order.
// It reads only the narrow supported blob and never triggers the fraction or
// names blob decode.
func SupportedCodes() []string {
	return supported.Get()
}

func localeNames(loc Locale, code string) currencyNames {
	for {
		rec, ok := namesByLocale.Get(loc)
		if !ok {
			return currencyNames{}
		}
		if names, found := rec.codes[code]; found {
			return names
		}
		if !rec.hasParent {
			return currencyNames{}
		}
		loc = rec.parent
	}
}

func pluralIndex(plural string) int {
	switch plural {
	case "zero":
		return pluralZero
	case "one":
		return pluralOne
	case "two":
		return pluralTwo
	case "few":
		return pluralFew
	case "many":
		return pluralMany
	case "", "other":
		return pluralOther
	default:
		return -1
	}
}
