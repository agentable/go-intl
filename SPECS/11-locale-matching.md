# Locale negotiation

A constructor negotiates over the locale data needed by that service. Preserve the request order, canonicalize identities and remove duplicates by first occurrence. Separate the displayed resolved locale from the locale that actually owns its data. Aliases may legitimately share a data record.

Lookup removes the Unicode extension and tries the request then successively less specific candidates, dropping a singleton together with its suffix. Exhausting one request advances to the next. Constructor lookup may ultimately use its default data locale. Static `SupportedLocalesOf` returns the canonical requested entries supported by the service in request order, preserves their extensions, and omits unsupported requests. It reads only the matcher option.

Best fit compiles the available locales and their maximized identities once. An exact match for the first request wins immediately. Score other candidates by maximized identity using generated CLDR written-language matching rules, including directional rules, region variables and paradigm preferences. A zero distance can still tie. Apply the request-order and derived-alias penalties and the rejection threshold. Keep memoization bounded even when every incoming language list is new.

Equal scores across requests favor the earlier request. For one request,
when two directly backed locales tie, prefer the exact canonical tag after
removing the Unicode `u` extension. Variants and private use still count.
Break remaining ties by availability order. A derived alias retains its
distance penalty during scoring. For example, PluralRules resolves
`qaa, en-US-u-nu-thai` to `en-US`. Both `en` and `en-US` have their own
data, and PluralRules ignores the numbering system extension.

Resolve only Unicode keys relevant to the constructor. Start from the available data locale's default for each key. A supported request extension can replace the default. An equal explicit option preserves the extension, a different supported option supersedes it and removes its addition, and a well-formed unsupported value leaves the negotiated choice intact. Malformed option syntax fails at the owning validation step. Reinsert retained extensions in canonical order before private use. For a set of actual application resources, see [resource matching](80-x-modules.md).
