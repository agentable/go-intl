package ecma402

import "github.com/agentable/go-intl/internal/localeid"

// IsWellFormedUnicodeType checks the BCP 47 Unicode locale extension type
// syntax used by ca/co/nu and similar Intl options.
func IsWellFormedUnicodeType(value string) bool {
	return localeid.IsUnicodeType(value)
}

// InvalidUnicodeTypeOptionError returns an invalid-option error for options
// whose value must use Unicode locale extension type syntax.
func InvalidUnicodeTypeOptionError(owner, name, value, loc string) error {
	return InvalidOptionErrorExpected(owner, name, value, loc, "a Unicode locale extension type", nil)
}

// ValidateUnicodeTypeOption validates an optional option whose non-empty value
// must use Unicode locale extension type syntax.
func ValidateUnicodeTypeOption(owner, name, value, loc string) error {
	if value == "" || IsWellFormedUnicodeType(value) {
		return nil
	}
	return InvalidUnicodeTypeOptionError(owner, name, value, loc)
}

// IsWellFormedCurrencyCode mirrors ECMA-402 sec-iswellformedcurrencycode.
// A currency is well-formed iff its uppercase form is exactly three ASCII
// letters A-Z.
func IsWellFormedCurrencyCode(currency string) bool {
	return len(currency) == 3 && isASCIIAlpha(currency)
}

// CanonicalCurrencyCode returns the ECMA-402 ASCII-uppercase currency code
// canonical form.
func CanonicalCurrencyCode(currency string) string {
	return asciiUpper(currency)
}

// InvalidCurrencyCodeOptionError returns an invalid-option error for options
// whose value must use ECMA-402 currency-code syntax.
func InvalidCurrencyCodeOptionError(owner, name, value, loc string) error {
	return InvalidOptionErrorExpected(owner, name, value, loc, "a three-letter ASCII currency code", nil)
}

// InvalidUnitIdentifierOptionError returns an invalid-option error for options
// whose value must use ECMA-402 unit-identifier syntax.
func InvalidUnitIdentifierOptionError(owner, name, value, loc string) error {
	return InvalidOptionErrorExpected(owner, name, value, loc, "a sanctioned unit identifier or <unit>-per-<unit> compound", nil)
}

// DateTimeFieldCodes returns the identifiers accepted by DisplayNames.of.
func DateTimeFieldCodes() [12]string {
	return [12]string{
		"era",
		"year",
		"quarter",
		"month",
		"weekOfYear",
		"weekday",
		"day",
		"dayPeriod",
		"hour",
		"minute",
		"second",
		"timeZoneName",
	}
}
