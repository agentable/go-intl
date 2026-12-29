# Locale negotiation

A constructor negotiates over the locale data needed by that service. Preserve the request order, canonicalize identities and remove duplicates by first occurrence. Separate the displayed resolved locale from the locale that actually owns its data. Aliases may legitimately share a data record.

Lookup removes the Unicode extension and tries the request then successively
less specific candidates, dropping trailing singletons after each truncation.
Skip candidates longer than the longest available tag while keeping complete
subtags. For example, `fr-x-shop-aaa` can match `fr-x-shop`, but `fr-x-shopper`
cannot. Exhausting one request advances to the next. Constructor lookup may
ultimately use its default data locale.

Static `SupportedLocalesOf` returns the canonical requested entries supported by the service in request order, preserves their extensions, and omits unsupported requests. It reads only the matcher option.

Best fit compiles the available locales and their maximized identities once. An exact match for the first request wins immediately. Score other candidates by maximized identity using generated CLDR written-language matching rules, including directional rules, region variables and paradigm preferences. A zero distance can still tie. Apply the request-order and derived-alias penalties and the rejection threshold. Keep memoization bounded even when every incoming language list is new.

After stripping the Unicode extension, best fit requires an exact match
for `und` alone or followed only by extensions or private use. For example,
`und-t-fr` supplies no language, script or region for distance scoring. This also applies to the zero Go locale, which
represents `und`. With English and French data, `und, fr` selects French and
`SupportedLocalesOf` returns only `fr`. An explicit script or region, as in
`und-Arab`, still participates in maximization.

Service constructors match pseudolocales such as `en-XA` and `en-psaccent`
using the ordinary locale rules. For `en-XA, fr`, DateTimeFormat lists both
requests as supported. With the bundled data and UTC, best fit selects
`en-GB` and formats May 8, 2026 as `08/05/2026` by default. Lookup selects
`en` and formats the same date as `5/8/2026`.

Deduplicate canonical tags before removing Unicode extensions. Two tags
that differ only in their `u` extensions still count as distinct preferences.
Each preceding distinct preference adds 40 to the score. A score must be
below 838. An exact data match in position 21 can still win with 800, but
the penalty alone reaches 840 in position 22. If no candidate qualifies,
constructors use their default. `SupportedLocalesOf` tests each preference
independently, so it can include a locale from any position.

Best fit can match across languages when the script and region agree.
For example, NumberFormat lists `qaa-FR-u-nu-thai` as supported and resolves
it to `fr-u-nu-thai` with a score of 800. Prepending `und` leaves that
support result unchanged, but raises the score to 840, so the constructor
falls back to `en`. Use `intl.Lookup` to require a prefix match.

Equal scores across requests favor the earlier request. For one request,
when two directly backed locales tie, prefer the exact canonical tag after
removing the Unicode `u` extension. Variants and private use still count.
Break remaining ties by availability order. A derived alias retains its
distance penalty during scoring. For example, PluralRules resolves
`qaa, en-US-u-nu-thai` to `en-US`. Both `en` and `en-US` have their own
data, and PluralRules ignores the numbering system extension.
NumberFormat selects `ar-EG` with Arabic digits for `ar-EG`. With
`ar-EG-x-shop` the tie goes to `ar` with Latin digits. Specify
`ar-EG-u-nu-arab-x-shop` to request Arabic digits explicitly.

Resolve only Unicode keys relevant to the constructor. Start from the available data locale's default for each key. A supported request extension can replace the default. An equal explicit option preserves the extension, a different supported option supersedes it and removes its addition, and a well-formed unsupported value leaves the negotiated choice intact. Malformed option syntax fails at the owning validation step. Reinsert retained extensions in canonical order before private use. For a set of actual application resources, see [resource matching](80-x-modules.md).
