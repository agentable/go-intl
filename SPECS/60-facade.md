# The root Intl namespace

Import a constructor package to resolve a reusable formatter. The root namespace provides aliases for public constructor types, common option pointer helpers and shared error categories. Keep formatter-specific option types and construction in the package that owns their behavior. A root one-shot formatter would hide repeated negotiation and construction in caller loops.

`GetCanonicalLocales` returns the canonical identities from an ordered locale list, retaining the first occurrence of each. Service-specific `SupportedLocalesOf` lives with each formatter. It tells a caller whether a requested locale can be served without falling back to the implicit default.

Use the typed root accessors for supported calendars, currencies, numbering systems, time zones, and units. Their results are sorted, canonical and caller-owned. Calendar support follows generated pattern and arithmetic support. Include required simple digit numbering systems where digit substitution is available. Time zones expose the primary registry projection. Units expose sanctioned simple unit identifiers, independently of compound-unit syntax accepted by NumberFormat. [Locale data](50-cldr-data.md)
