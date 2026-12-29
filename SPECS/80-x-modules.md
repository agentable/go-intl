# Application resource matching

Import [`x/localematcher`](../x/README.md), build `localematcher.New(available, opts)`,
and call `Match(requested)` to select an actual resource. The result is a
canonical member of the supplied set or a false presence flag. The caller
chooses the fallback. This experimental API follows the
[`Intl.LocaleMatcher` draft](https://github.com/tc39/proposal-intl-localematcher/blob/c35e7b759f698b16e9d73d8e98647207e35a14ce/spec.emu).

Construction canonicalizes and deduplicates available locales and rejects Unicode u extensions on them before reading options. `Options.Algorithm` accepts `intl.BestFit` (default) or `intl.Lookup` as a plain value. Snapshot the available set during construction. The zero matcher has an empty resource set. Concurrent matches share immutable availability and bounded request caching.

Lookup indexes the supplied tags without maximizing them or compiling distance
rules. It tries each exact request first. After a truncation, skip all consecutive
trailing singletons before the next lookup. For example, `en-x-shop-a-b-app`
falls back to `en-x-shop` in one step. Given only de-DE, a request for de cannot fabricate a German parent resource. Requested Unicode extensions never become part of the returned resource tag. Best fit reuses the same CLDR language-matching profile and rejection threshold as service negotiation. Only service availability may expand derived locale aliases. The resource matcher compiles the exact supplied set.

After removing the Unicode extension, best fit requires an exact resource
match for `und` alone or with only extensions or private use, including
`und-t-fr` and `und-x-archive`. For example, `und-x-archive` matches
`und-u-nu-thai-x-archive`, while `en` and `und-x-app` both miss that resource.
A supplied `und` can match `und` with a true presence flag. Lookup retains
its usual prefix behavior, so it can also match `und-x-app` to `und`.

Sharing a script and region can bring different languages below the
distance threshold. For example, `de-CH` can select `fr-CH`, while `fr-FR`
is too distant. Use lookup when only prefix matches are acceptable.
The request-order penalty limits best fit to the first 21 distinct
preferences. If none qualifies, `Match` returns a false presence flag.

For resources `en` and `en-US`, preferences `ko, en-US-u-nu-thai` select
`en-US` in either resource order. The second preference wins and its exact
tag breaks the tie. For resources `fr` and `en`, preferences `fr-CA, en`
select `fr` because equal scores across different preferences preserve
request order. See [locale negotiation](11-locale-matching.md).
