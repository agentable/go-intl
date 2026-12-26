package tz

import (
	"errors"
	"fmt"
)

// ErrInvalidTimeZone classifies malformed offsets and unregistered time-zone names.
var ErrInvalidTimeZone error = invalidTimeZoneError{}

// ErrUnsupportedTimeZone classifies registered time zones whose transition data
// cannot be loaded by the host runtime.
var ErrUnsupportedTimeZone error = unsupportedTimeZoneError{}

type invalidTimeZoneError struct {
	reason string
	name   string
}

func (e invalidTimeZoneError) Error() string {
	reason := e.reason
	if reason == "" {
		reason = "invalid time zone"
	}
	if e.name != "" {
		return fmt.Sprintf("tz: %s %q", reason, e.name)
	}
	return "tz: " + reason
}

func (invalidTimeZoneError) Is(target error) bool {
	_, ok := target.(invalidTimeZoneError)
	return ok
}

type unsupportedTimeZoneError struct {
	reason string
	name   string
	err    error
}

func (e unsupportedTimeZoneError) Error() string {
	reason := e.reason
	if reason == "" {
		reason = "unsupported time zone"
	}
	if e.name != "" {
		if e.err != nil {
			return fmt.Sprintf("tz: %s %q: %v", reason, e.name, e.err)
		}
		return fmt.Sprintf("tz: %s %q", reason, e.name)
	}
	return "tz: " + reason
}

func (e unsupportedTimeZoneError) Unwrap() error {
	return e.err
}

func (unsupportedTimeZoneError) Is(target error) bool {
	if target == errors.ErrUnsupported {
		return true
	}
	_, ok := target.(unsupportedTimeZoneError)
	return ok
}

func invalidTimeZone(name string) error {
	return invalidTimeZoneError{name: name}
}

func invalidOffset(name string) error {
	return invalidTimeZoneError{reason: "invalid offset", name: name}
}

func unavailableTimeZone(name string, err error) error {
	return unsupportedTimeZoneError{reason: "load transitions for registered identifier", name: name, err: err}
}
