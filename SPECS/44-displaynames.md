# Display names

Choose a type at construction, then call `Of(code)` to localize language, region, script, currency, calendar or date-time field identifiers. The result `(name, ok, err)` distinguishes a present name, absence under the none fallback, and an invalid code. Code fallback uses the canonical code when a well-formed identifier has no display name. Keep absence distinct from a successful empty string. Malformed codes produce an error matching `intl.ErrInvalidValue` even with fallback enabled.

Normalize each code using the grammar for its selected type. Use shared language identity parsing for language names, including grammatical unknown subtags. A dialect match can consume specific components. Compose remaining localized script, region and variant qualifiers in locale display order with localized separators, brackets and nesting. Standard mode retains the base-language presentation. Resolve style fallbacks within a locale's data. An explicit empty name stops fallback.

Load calendar names only for identifiers and source aliases listed under CLDR's BCP 47 `ca` key. For example, `gregory` looks up `gregorian`. The label `core` is a well-formed input with no calendar name, so it follows the selected fallback.

Currency names use the standalone `displayName`. Symbols and quantity-specific forms belong to [NumberFormat](20-numberformat.md). With the pinned data, Catalan has quantity forms for `CNX` but no standalone name. DisplayNames returns `CNX` under code fallback and no name under none.

Use the ordinary CLDR parent chain for both table compression and name lookup. An explicit parent of `und` ends inheritance. For example, `zh-Hant-HK` can inherit from `zh-Hant`, whose missing names stay absent even when `zh` has a translation. With the pinned data, `zh-TW` composes `en-US` as 英文（美國）. For the missing script `Kawi`, `zh-Hant` returns the code under code fallback and no name under none.

Preserve the language-display option only for language resolved options. A supported-locale query reads its matcher option independently of the required display type. Scope display-name data to the selected family so a simple code lookup need not decode unrelated tables.

For language names, extensions and private use invalidate the code. Given an unfamiliar language and a known region, code fallback can produce zz (United States) in English. Under none, an unknown required component leaves the whole name absent. Use locale data for the requested display language throughout. Normalize nested parentheses only in the joined qualifiers before inserting them into the locale pattern.
