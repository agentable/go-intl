package intl

import (
	"errors"
	"fmt"
	"strings"
)

// ErrorKind classifies Intl errors for stable category inspection on [*Error].
type ErrorKind string

const (
	// InvalidOption classifies invalid options and incompatible option combinations.
	InvalidOption ErrorKind = "invalidOption"
	// UnsupportedOption classifies valid options not backed by the active implementation.
	UnsupportedOption ErrorKind = "unsupportedOption"
	// InvalidValue classifies malformed, non-finite, or out-of-range runtime values.
	InvalidValue ErrorKind = "invalidValue"
)

var (
	// ErrInvalidOption classifies constructor and SupportedLocalesOf option
	// validation failures.
	ErrInvalidOption = sentinelOf(InvalidOption)
	// ErrRoundingTypeConflict identifies a valid rounding increment greater
	// than one combined with a rounding strategy other than fraction digits.
	// These errors also match [ErrInvalidOption].
	ErrRoundingTypeConflict = errors.New("intl: rounding increment requires fraction digit rounding")
	// ErrUnsupportedOption classifies valid options not backed by the active
	// implementation. It also matches [errors.ErrUnsupported].
	ErrUnsupportedOption = sentinelOf(UnsupportedOption)
	// ErrInvalidValue classifies malformed, non-finite, or otherwise invalid
	// runtime formatting values and codes.
	ErrInvalidValue = sentinelOf(InvalidValue)
)

type kindError struct {
	kind ErrorKind
}

func sentinelOf(kind ErrorKind) error {
	return kindError{kind: kind}
}

func (e kindError) Error() string {
	return "intl: " + e.kind.label()
}

func (e kindError) Is(target error) bool {
	if target == errors.ErrUnsupported {
		return e.kind == UnsupportedOption
	}
	if other, ok := target.(kindError); ok {
		return e.kind == other.kind
	}
	return false
}

// Error records structured context for caller-fixable Intl failures.
//
// Extract with:
//
//	detail, ok := errors.AsType[*intl.Error](err)
type Error struct {
	Kind     ErrorKind
	Owner    string
	Name     string
	Value    string
	Locale   string
	Expected string
	Err      error
}

// NewError constructs a structured [*Error] carrying stable machine-readable
// context and wrapping its category sentinel plus any underlying cause.
func NewError(kind ErrorKind, owner, name, value, locale, expected string, cause error) error {
	err := &Error{
		Kind:     kind,
		Owner:    owner,
		Name:     name,
		Value:    value,
		Locale:   locale,
		Expected: expected,
		Err:      causeWithKind(kind, cause),
	}
	if err.Expected == "" {
		err.Expected = err.expectedText()
	}
	return err
}

func causeWithKind(kind ErrorKind, cause error) error {
	sentinel := sentinelOf(kind)
	if cause == nil {
		return sentinel
	}
	if errors.Is(cause, sentinel) {
		return cause
	}
	return errors.Join(sentinel, cause)
}

func (e *Error) Error() string {
	var b strings.Builder
	b.WriteString(e.Owner)
	b.WriteString(": ")
	b.WriteString(e.Kind.label())
	if e.Name != "" {
		b.WriteByte(' ')
		b.WriteString(e.Name)
	}
	if e.Locale != "" {
		fmt.Fprintf(&b, " for locale %q", e.Locale)
	}
	if expected := e.expectedText(); expected != "" {
		b.WriteString(": expected ")
		b.WriteString(expected)
	}
	b.WriteString("; got ")
	if e.Value == "" {
		b.WriteString("empty value")
	} else {
		fmt.Fprintf(&b, "%q", e.Value)
	}
	return b.String()
}

func (e *Error) Unwrap() error {
	return e.Err
}

func (e *Error) Is(target error) bool {
	if target == errors.ErrUnsupported {
		return e.Kind == UnsupportedOption
	}
	if other, ok := target.(kindError); ok {
		return e.Kind == other.kind || errors.Is(e.Err, other)
	}
	return false
}

func (e *Error) expectedText() string {
	if e.Expected != "" {
		return e.Expected
	}
	switch e.Kind {
	case InvalidOption:
		if e.Name != "" {
			return fmt.Sprintf("a supported value for option %q", e.Name)
		}
		return "a supported option value"
	case UnsupportedOption:
		if e.Name != "" {
			return fmt.Sprintf("an implementation-supported value for option %q", e.Name)
		}
		return "an implementation-supported option value"
	case InvalidValue:
		if e.Name != "" {
			return fmt.Sprintf("a well-formed Intl value for %q", e.Name)
		}
		return "a well-formed Intl value"
	default:
		return ""
	}
}

func (k ErrorKind) label() string {
	switch k {
	case InvalidOption:
		return "invalid option"
	case UnsupportedOption:
		return "unsupported option"
	case InvalidValue:
		return "invalid value"
	default:
		return string(k)
	}
}
