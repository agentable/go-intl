# Application resource matching

A caller with translated resources builds `x/localematcher.New(available, opts)` and calls `Match(requested)` to select an actual resource. The result is a canonical member of the supplied set or a false presence flag. This proposal-defined surface is separate from the standardized root constructors. Application fallback policy belongs to the caller.

Construction canonicalizes and deduplicates available locales and rejects Unicode u extensions on them before reading options. `Options.Algorithm` accepts `intl.BestFit` (default) or `intl.Lookup` as a plain value. Snapshot the available set during construction. The zero matcher has an empty resource set. Concurrent matches share immutable availability and bounded request caching.

Lookup truncates each request in turn. Given only de-DE, a request for de cannot fabricate a German parent resource. Requested Unicode extensions never become part of the returned resource tag. Best fit reuses the same CLDR language-matching profile and rejection threshold as service negotiation. Only service availability may expand derived locale aliases. The resource matcher compiles the exact supplied set. [Locale negotiation](11-locale-matching.md)
