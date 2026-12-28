package intl

import (
	"errors"
	"strings"
	"testing"
)

func TestErrorCategoriesAndContext(t *testing.T) {
	t.Parallel()

	cause := errors.New("boom")
	for _, tc := range []struct {
		kind        ErrorKind
		sentinel    error
		unsupported bool
	}{
		{InvalidOption, ErrInvalidOption, false},
		{UnsupportedOption, ErrUnsupportedOption, true},
		{InvalidValue, ErrInvalidValue, false},
	} {
		err := NewError(tc.kind, "numberformat", "style", "bad", "en-US", "a valid style", cause)
		if !errors.Is(err, tc.sentinel) {
			t.Errorf("errors.Is(%v, %v) = false", err, tc.sentinel)
		}
		if !errors.Is(err, cause) {
			t.Errorf("errors.Is(%v, cause) = false", err)
		}
		if got := errors.Is(err, errors.ErrUnsupported); got != tc.unsupported {
			t.Errorf("errors.Is(%v, ErrUnsupported) = %v, want %v", err, got, tc.unsupported)
		}
		detail, ok := errors.AsType[*Error](err)
		if !ok || detail.Kind != tc.kind || detail.Owner != "numberformat" || detail.Name != "style" || detail.Value != "bad" || detail.Locale != "en-US" {
			t.Errorf("AsType[*Error] = %+v, %v", detail, ok)
		}
		msg := err.Error()
		if strings.Count(msg, `"bad"`) != 1 {
			t.Errorf("Error() printed value != 1 time: %q", msg)
		}
	}

	// Distinct *Error pointers must not falsely match via errors.Is.
	e1 := NewError(InvalidOption, "a", "x", "1", "", "", nil)
	e2 := NewError(InvalidOption, "b", "y", "2", "", "", nil)
	if errors.Is(e1, e2) {
		t.Errorf("distinct *Error values should not match via errors.Is")
	}
}

type countingError struct{ visits int }

func (*countingError) Error() string { return "cause" }

func (e *countingError) Is(error) bool {
	e.visits++
	return false
}

func TestErrorIsVisitsCauseOnce(t *testing.T) {
	t.Parallel()

	cause := new(countingError)
	var err error = cause
	for range 12 {
		err = NewError(InvalidOption, "receipt", "style", "bad", "en", "", err)
	}
	cause.visits = 0
	if errors.Is(err, ErrInvalidValue) || cause.visits != 1 {
		t.Errorf("unmatched errors.Is visited cause %d times, want 1", cause.visits)
	}
}

func TestErrorNestedCategories(t *testing.T) {
	t.Parallel()

	inner := NewError(UnsupportedOption, "numberformat", "style", "bad", "en", "", nil)
	outer := NewError(InvalidOption, "receipt", "style", "bad", "en", "", inner)
	for _, target := range []error{ErrInvalidOption, ErrUnsupportedOption, errors.ErrUnsupported} {
		if !errors.Is(outer, target) {
			t.Errorf("errors.Is(outer, %v) = false", target)
		}
	}
	if detail, ok := errors.AsType[*Error](outer); !ok || detail.Kind != InvalidOption {
		t.Errorf("errors.AsType[*Error](outer) = %v, %v, want outer error", detail, ok)
	}
}
