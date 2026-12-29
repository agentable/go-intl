package pattern

import (
	"fmt"
	"strings"
)

const (
	MinCompactMagnitude = 3
	MaxCompactMagnitude = 19
)

type CompactPattern struct {
	CompactAffixes
	Negative  *CompactAffixes
	Exponent  int
	HasNumber bool
}

type CompactAffixes struct {
	Prefix, Suffix string
	// Minus is the byte index of an unquoted minus in the prefix or suffix.
	// A negative index means the subpattern contains no sign placeholder.
	Minus         int
	MinusInSuffix bool
}

// ParseCompact reads the exponent from the positive LDML subpattern and
// retains explicit negative affixes. Quoted punctuation and digits are literal.
func ParseCompact(magnitude int, raw string) (CompactPattern, error) {
	out := CompactPattern{Exponent: magnitude}
	affixes := &out.CompactAffixes
	affixes.Minus = -1
	var prefix, suffix strings.Builder
	text := &prefix
	quoted := false
	number := ""
	var positiveCurrencies, currencies int
	for i := 0; i < len(raw); {
		c := raw[i]
		if c == '\'' {
			if i+1 < len(raw) && raw[i+1] == '\'' {
				text.WriteByte('\'')
				i += 2
			} else {
				quoted = !quoted
				i++
			}
			continue
		}
		if !quoted && c == ';' {
			if out.Negative != nil {
				return CompactPattern{}, fmt.Errorf("compact pattern %q has extra subpatterns: %w", raw, ErrInvalid)
			}
			if strings.TrimSpace(raw[i+1:]) == "" {
				return CompactPattern{}, fmt.Errorf("compact pattern %q has an empty negative subpattern: %w", raw, ErrInvalid)
			}
			positiveCurrencies, currencies = currencies, 0
			out.Prefix, out.Suffix = prefix.String(), suffix.String()
			out.Negative = &CompactAffixes{Minus: -1}
			affixes = out.Negative
			prefix.Reset()
			suffix.Reset()
			text = &prefix
			i++
			continue
		}
		if !quoted && text == &prefix && (c == '#' || c == '0') {
			start := i
			for i < len(raw) && strings.IndexByte("#0,.", raw[i]) >= 0 {
				i++
			}
			if out.Negative == nil {
				number = raw[start:i]
			}
			text = &suffix
			continue
		}
		if strings.HasPrefix(raw[i:], "¤") {
			// Once unquoted, a literal currency sign would become a placeholder.
			if quoted {
				return CompactPattern{}, fmt.Errorf("compact pattern %q has a quoted currency sign: %w", raw, ErrInvalid)
			}
			currencies++
		}
		if !quoted && c == '-' && out.Negative != nil {
			affixes.Minus = text.Len()
			affixes.MinusInSuffix = text == &suffix
		}
		text.WriteByte(c)
		i++
	}
	if quoted {
		return CompactPattern{}, fmt.Errorf("compact pattern %q has an unclosed quote: %w", raw, ErrInvalid)
	}
	if out.Negative != nil && positiveCurrencies != currencies {
		return CompactPattern{}, fmt.Errorf("compact pattern %q has mismatched currency placeholders: %w", raw, ErrInvalid)
	}
	affixes.Prefix, affixes.Suffix = prefix.String(), suffix.String()
	out.HasNumber = number != ""
	if number == "0" && out.Prefix == "" && out.Suffix == "" {
		out.Exponent = 0
	} else if zeros := strings.Count(number, "0"); zeros > 0 {
		out.Exponent = magnitude + 1 - zeros
	}
	return out, nil
}
