# Locale identity

Use `locale.Parse` for one Unicode locale identifier, `ParseList` for ordered preferences, and `New` to override fields with typed options. Identity survives independently of installed formatting data. A grammatical but unfamiliar language, variant, calendar, or keyword remains representable.

## Parse before canonicalizing

Validate the original spelling before applying aliases. Reject malformed subtags, underscores, duplicate variants (including those in transformed-language components), and duplicate extension singletons. Apply the Unicode locale identifier grammar. Preserve canonical variants, transformed, Unicode and other extensions and private use. Normalize casing, order and key-specific aliases. A value valid for one key does not become an alias for another. Bare Unicode keys represent present empty types. Thus `en-u-kn` carries true numeric collation and a missing key does not.

`New` applies explicit language, script, region and keyword overrides to a parsed identity. A nil pointer preserves the existing value. An explicitly empty string must pass the option's validation and cannot silently select omission. Preserve unrelated extension and private-use state. Locale constructor options and raw tag grammar have distinct coercion rules, including first-day-of-week values.

## Identity and projections

`String` and text marshaling expose canonical BCP 47 text. `BaseName` omits extension sequences. Use `Equal` for equality and canonical text for keys. A zero Locale represents `und`. An explicit unknown script or region remains present even if it cannot select a known text direction or zone set.

Maximize and minimize only the language/script/region through the generated likely-subtags mapping, preserving variants and extensions. Distinguish absent from explicitly unknown components at the identity boundary. Locale info getters derive preferences from generated regional/script data and honor explicit Unicode keywords in their own domain. Return caller-owned collections. A regionless locale and a region with an empty zone set carry different information. Week information uses Monday=1 through Sunday=7 at the JSON boundary. Unknown script direction omits the direction field. [Record shapes](73-json-records.md)

Calendar preference uses region then world fallback, intersects preferences with supported calendars, and returns gregory when empty. An explicit ca selects a singleton. For hour cycles prefer language-region time data before region time data at each regional candidate. Consider rg override then base, subdivision or likely region. An explicit hc selects a singleton, and the final fallback is h23. Treat no and nb as distinct locale identities. A partial x/text representation cannot replace the complete original canonical identity.
