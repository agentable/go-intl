# Display names

Choose a type at construction, then call `Of(code)` to localize language, region, script, currency, calendar or date-time field identifiers. The result `(name, ok, err)` distinguishes a present name, absence under the none fallback, and an invalid code. Code fallback uses the canonical code when a well-formed identifier has no display name. Keep absence distinct from a successful empty string. Malformed codes produce an error matching `intl.ErrInvalidValue` even with fallback enabled.

Normalize each code using the grammar for its selected type. Use shared language identity parsing for language names, including grammatical unknown subtags. In dialect mode, try the most specific translated prefix before the bare language. A dialect name can exist even when the bare language has no translation. Compose remaining localized script, region and variant qualifiers in locale display order with localized separators, brackets and nesting. Standard mode retains the base-language presentation. Resolve style fallbacks within a locale's data. An explicit empty name stops fallback.

Load calendar names only for identifiers and source aliases listed under CLDR's BCP 47 `ca` key. For example, `gregory` looks up `gregorian`. The label `core` is a well-formed input with no calendar name, so it follows the selected fallback.

Currency names use the standalone `displayName`. A missing or null field allows parent lookup. An explicit empty string returns `("", true, nil)` under either fallback. Symbols and quantity-specific forms belong to [NumberFormat](20-numberformat.md). With the pinned data, Catalan has quantity forms for `CNX` but no standalone name. DisplayNames returns `CNX` under code fallback and no name under none.

Use the ordinary CLDR parent chain for both table compression and name lookup. An explicit parent of `und` ends inheritance. For example, `zh-Hant-HK` can inherit from `zh-Hant`, whose missing names stay absent even when `zh` has a translation. With the pinned data, `zh-TW` composes `en-US` as 英文（美國）. For the missing script `Kawi`, `zh-Hant` returns the code under code fallback and no name under none.

Preserve the language-display option only for language resolved options. A supported-locale query reads its matcher option independently of the required display type. Scope display-name data to the selected family so a simple code lookup need not decode unrelated tables.

For language names, extensions and private use invalidate the code. Given an unfamiliar language and a known region, code fallback can produce zz (United States) in English. Under none, an unknown required component leaves the whole name absent. Use locale data for the requested display language throughout. Normalize nested parentheses only in the joined qualifiers before inserting them into the locale pattern.

In English dialect mode, Go uses the `zh-Hans` name in `zh-Hans-CN` and translates both variants of `sl-rozaj-1994` in canonical order. The [Node observations](../displaynames/testdata/divergences.md) record the differences in the composed name and the `none` fallback.

## Data generation

A complete installation must supply at least one reachable name for each of the six display types through the default locale's lookup chain. Check the keys used after normalization. A region table with only `us` cannot serve a lookup for `US`. Individual codes may be missing.

Filter language keys using the language identifier grammar. Store only the twelve ECMA-402 date-time fields, mapping CLDR `dayperiod`, `week` and `zone` to `dayPeriod`, `weekOfYear` and `timeZoneName`.

The locale pattern and any supplied separator must contain both `{0}` and `{1}`. Either may appear first or recur. A missing or null separator inherits the nearest supplied separator. When the parent chain has none, use `{0}, {1}`. Reject an empty separator, unpaired braces and unknown placeholders before writing the tables.
