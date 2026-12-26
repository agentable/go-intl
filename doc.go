// Package intl provides the shared zero-dependency error categories,
// structured error detail, and cross-package enums for go-intl formatters.
//
// Import formatter packages directly for formatting:
//   - github.com/agentable/go-intl/locale
//   - github.com/agentable/go-intl/numberformat
//   - github.com/agentable/go-intl/datetimeformat
//   - github.com/agentable/go-intl/pluralrules
//   - github.com/agentable/go-intl/listformat
//   - github.com/agentable/go-intl/relativetimeformat
//   - github.com/agentable/go-intl/durationformat
//   - github.com/agentable/go-intl/displaynames
//   - github.com/agentable/go-intl/decimal
//
// This root package imports only the Go standard library (errors, fmt, strings)
// and carries zero CLDR data, so single-formatter services can inspect errors
// and pass shared enums without pulling in any other formatter.
//
// # Errors
//
// Classify formatter errors with errors.Is against the three orthogonal
// category sentinels:
//   - [ErrInvalidOption]: invalid constructor or SupportedLocalesOf options.
//   - [ErrUnsupportedOption]: valid option unsupported by this implementation (also matches [errors.ErrUnsupported]).
//   - [ErrInvalidValue]: malformed, non-finite, or out-of-range runtime input.
//
// Inspect structured fields with errors.AsType[*intl.Error](err).
package intl
