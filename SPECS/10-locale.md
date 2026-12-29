# Locale identity

Use `locale.Parse` for one Unicode locale identifier, `ParseList` for ordered preferences, `Canonicalize` for deduplicated canonical order, and `New` to override fields with typed value `Options`. Identity survives independently of installed formatting data. A grammatical but unfamiliar language, variant, calendar, or keyword remains representable.

## Parse before canonicalizing

Validate the original spelling before applying aliases. Reject malformed subtags, underscores, duplicate variants (including those in transformed-language components), and duplicate extension singletons. Apply the Unicode locale identifier grammar. Preserve canonical variants, transformed, Unicode and other extensions and private use. Normalize casing, order and key-specific aliases. A value valid for one key does not become an alias for another. Bare Unicode keys represent present empty types. Thus `en-u-kn` carries true numeric collation and a missing key does not.

`New` applies explicit language, script, region and keyword overrides to a parsed identity. Option errors carry the canonical input tag before any overrides. A malformed tag fails first and leaves `Error.Locale` empty. Empty option strings preserve the existing value (pointer overrides such as `Numeric` distinguish explicit `false` from omission). Preserve unrelated extension and private-use state. Locale constructor options and raw tag grammar have distinct coercion rules, including first-day-of-week values.

## Identity and projections

`String` and text marshaling expose canonical BCP 47 text. `BaseName` omits extension sequences. Use `Equal` for equality and canonical text for keys. A zero Locale represents `und`. An explicit unknown script or region remains present even if it cannot select a known text direction or zone set.

Maximize and minimize the language, script and region through the generated likely-subtags mapping. After an unsuccessful three-part lookup, try language with script, language with region, then language alone. For example, `und-Arab-FR` maximizes to `ar-Arab-FR`, while the full mapping for `und-Arab-GB` gives `ur-Arab-GB`. If the language has no matching row, preserve the original tag. Only explicit `und` uses the `und` rows for identity and region aliases. Thus `qaa-Armn-SU` takes the first region alias `RU`, while `und-Armn-SU` selects `AM`.

Canonicalize each result, preserving unrelated variants, extensions and private use. Inferring Chinese activates the `zh-guoyu` alias, so `und-CN-guoyu` maximizes to `zh-Hans-CN` and minimizes to `zh`. Both results retain their identity through text and JSON round trips.

When sharing locale keys across runtimes, generate all keys from the original
tags with the same canonicalizer. Go keeps the first value of a repeated
transformed key. Sorting `en-t-m0-ungegn-m0-alaloc` before parsing can
change that value. Rewriting `en-US-posix` as `en-US-u-va-posix` also
moves the variant into an extension that survives a `Variants` override.
The bundled CLDR aliases map `sgn-NO` to `nsi` and `en-u-tz-cst6cdt` to
`en-u-tz-uschi`. See the [Node observations](../locale/testdata/divergences.md)
for differences in these aliases and in maximization.

## Locale information

Locale info getters derive preferences from generated regional/script data and honor explicit Unicode keywords in their own domain. If the tag, subdivision and likely subtags supply no region, use world region `001`. For example, `qaa` starts its week on Monday and has no known text direction, while `qaa-Arab` has right-to-left direction. Return caller-owned collections. A regionless locale and a region with an empty zone set carry different information. Week information uses Monday=1 through Sunday=7 at the JSON boundary. Unknown script direction omits the direction field. [Record shapes](73-json-records.md)

`WeekInfo` uses the first day and weekend of a known `rg` region, even when
that region inherits both from `001`. For example, `ar-EG-u-rg-mazzzz` has
the same Monday start and Saturday–Sunday weekend as `ar-MA`. An unknown
region override leaves the base preferences intact. Without a recognized
`rg` override, the ISO 8601 calendar starts the week on Monday. A recognized
`fw` weekday always takes precedence. Neither the calendar nor `fw` changes
the weekend.

Calendar preference uses region then world fallback, intersects preferences with supported calendars, and returns gregory when empty. An explicit ca selects a singleton. For hour cycles prefer language-region time data before region time data at each regional candidate. Consider rg override then base, subdivision or likely region. An explicit hc selects a singleton, and the final fallback is h23. Treat no and nb as distinct locale identities.
