# Options, errors and shared operations

Constructors take a typed `Options` struct by value. `Options{}` represents omitted properties. Use a pointer when an explicit zero or false has a distinct meaning, as in `MinimumFractionDigits`, `MaximumFractionDigits`, `FractionalDigits`, `Hour12`, and `locale.Options.Numeric`. Dereference and copy caller-owned pointers during construction. Resolve options in ECMA-402 order so multiple bad fields produce the same first error across entry points.

In conformance fixtures, omit an option to request its default. If the Go
options would silently treat an explicit value as omitted, such as
`"calendar": ""` in DateTimeFormat or `"minimumIntegerDigits": 0` in NumberFormat,
reject the fixture before construction so only a constructor error can
satisfy an `invalid_option` expectation. The calendar rejection case must
isolate one malformed, nonempty calendar identifier.

Keep each Node case under its matching major version directory, such as
`node-v26/`. Replay visits nested directories and includes the original
cases for recorded differences. For NumberFormat input and range endpoints,
JSON `null` converts to zero. Use the string `"NaN"` for a NaN input.

Keep abstract operations private. Share locale resolution, option grammar, pure decimal formatting, and mathematical-value conversion across the formatters that need the same semantics. Each formatter retains its own public inputs and error-returning operations. Preserve immutable internal slots. Return fresh slices or copies of pointed-to results whenever a caller could otherwise mutate subsequent observations.

Store retained Unicode keywords with the resolved locale. For example, a
formatter resolving `en-u-nu-arab-x-shop` to `en-u-nu-arab` must be able
to release the discarded private-use suffix. Concurrent callers may edit
their own parts while other calls continue using the same formatter.

Formatters may retain locale tags and string options. When a long-lived
formatter uses a short field sliced from a large request, copy that field
with `strings.Clone` before construction so the request can be collected.

Use `errors.Is` to match public errors through the full chain. A direct call to `(*intl.Error).Is` checks only the current category. Invalid options, unsupported capabilities, and invalid argument values/codes have distinct categories (`ErrInvalidOption`, `ErrUnsupportedOption`, `ErrInvalidValue`). `ErrUnsupportedOption` also matches `errors.ErrUnsupported`. Preserve the underlying cause and expose owner, field name, rejected value, expected input and relevant locale through `*intl.Error` (`errors.AsType[*intl.Error]`). Keep malformed syntax separate from legitimate negotiation fallback.

NumberFormat and PluralRules reject a valid increment greater than one
when the resolved rounding strategy uses significant digits or a precision
priority. The error matches both `intl.ErrRoundingTypeConflict` and
`intl.ErrInvalidOption`, including for implicit compact precision. Invalid
increments, earlier validation failures, and unequal fraction bounds match
only the option category. Check the specific cause first. Constructor
errors use the first requested locale or the default when omitted.
`Options.ValidateDigits`, `CanonicalizeTimeZone`, and `ResolveStyle` check
options without selecting a locale and leave `Error.Locale` empty.
Runtime range errors use the resolved locale.

Render string and parts through a common partition. Package-specific parts preserve typed fields, literal boundaries and the exact localized bytes, including whitespace and directional marks. [Record shapes](73-json-records.md)
