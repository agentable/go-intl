# Options, errors and shared operations

Constructors take a typed `Options` struct by value. `Options{}` represents omitted properties. Use a pointer when an explicit zero or false has a distinct meaning, as in `MinimumFractionDigits`, `MaximumFractionDigits`, `FractionalDigits`, `Hour12`, and `locale.Options.Numeric`. Dereference and copy caller-owned pointers during construction. Resolve options in ECMA-402 order so multiple bad fields produce the same first error across entry points.

In conformance fixtures, omit an option to request its default. If the Go
options would silently treat an explicit value as omitted, such as
`"calendar": ""` in DateTimeFormat or `"minimumIntegerDigits": 0` in NumberFormat,
reject the fixture before construction so only a constructor error can
satisfy an `invalid_option` expectation. The calendar rejection case must
isolate one malformed, nonempty calendar identifier. Likewise, test unit
casing with just `style` and `unit` so an earlier option cannot hide the error.
A static `supportedLocalesOf` call or a failure during formatting cannot
satisfy a constructor-error check.

Keep omitted keys distinct from JSON `null`. A null `hour12` or `numeric`
boolean becomes false. A null `numberingSystem` becomes the string `"null"`.
A zero `maximumFractionDigits` is valid. An explicit zero or null
`fractionalSecondDigits` must never select the DateTimeFormat default.

Keep each Node case under its matching major version directory, such as
`node-v26/`. Replay visits nested directories and includes the original
cases for recorded differences. Verify coverage from the operation, options
and observed parts, even if a case is renamed. For the time-zone name topic,
request a name style and observe a nonempty `timeZoneName` part alongside
the resolved options. A year alone cannot cover this topic.

When a successful fixture names an operation, include its result. Use
`expected` for `format`, `select` and `selectRange`, and `expectedRange` for
`formatRange`. Use `expectedParts` for `formatToParts` and `expectedRangeParts`
for `formatRangeToParts`. Empty strings and empty arrays are valid observations.
To check resolved options alone, the fixture may omit `feature`.

For maximization, check that `en` gains both missing subtags in `en-Latn-US`.
For Unicode extension canonicalization, use `en-u-ca-buddhist-ca-gregory`
without options and check that the first calendar wins. For digital
durations, request and resolve `digital` and observe minute and second
integers with a literal separator between them.

For rounding increments, `1.234` at two fraction digits gives `1.25` in
steps of `0.05` and `1.23` in steps of `0.01`. For rounding priority, use
the same input with `minimumSignificantDigits` set to 2 and
`maximumFractionDigits` set to 0. The `morePrecision` result is `1.234`, whereas
`lessPrecision` gives `1`.

NumberFormat and PluralRules
convert a JSON `null` input or range endpoint to zero. Require both keys in
a range. Use the string `"NaN"` for a NaN input.

For a DateTimeFormat difference with FormatJS, keep an equivalent Node
observation as the native witness. When Node itself differs, record its
original result and an independent manual fixture with the same inputs.
See the [date range differences](../datetimeformat/testdata/divergences.md).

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
