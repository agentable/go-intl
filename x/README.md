# Experimental locale matching

Use `x/localematcher` to choose a translation your application ships.
For a reader who requests `zh-HK`, the matcher selects `zh-Hant` from the
available translations below. If nothing matches, the application uses English.

```go
package main

import (
	"fmt"
	"log"

	"github.com/agentable/go-intl/locale"
	"github.com/agentable/go-intl/x/localematcher"
)

func main() {
	available := locale.MustParseList("en", "zh-Hans", "zh-Hant", "ja")
	matcher, err := localematcher.New(available, localematcher.Options{})
	if err != nil {
		log.Fatal(err)
	}

	requested, err := locale.ParseList("zh-HK")
	if err != nil {
		log.Fatal(err)
	}
	matched, ok := matcher.Match(requested)
	if !ok {
		matched = available[0]
	}
	fmt.Println(matched.String()) // zh-Hant
}
```

Use `MustParseList` for known, fixed tags and `ParseList` for user input.
Construct the matcher once and share it across requests.

Available locales must omit Unicode `u` extensions. Best fit counts
distinct canonical requests before removing those extensions to match
resources. With `en` and `fr` available, `en-AU-u-nu-thai, en-AU-u-nu-latn, fr`
selects `en`, while `en-AU, en-AU, fr` selects `fr` because the duplicate
counts only once. If you cache results for a matcher, key them by the
ordered list of complete canonical request tags.

Build the available list in priority order. Iterating over a Go map can
change which translation wins a tie. Index translations by the canonical
tag from `Locale.String()`. For example, `iw` and `he` share the key `he`.
The [catalog example](localematcher/example_test.go) keeps the first entry
for each key.

Build separate matchers for production and test catalogs. Best fit can select a
pseudolocale for an ordinary request. With `en-psaccent` and `en-US` in that
order, a request for `en` selects `en-psaccent` because the two resources tie.

`Options{}` selects best fit. With `fr-CH` and `es` available, a `de-CH`
request can select `fr-CH` because the script and region match. Best fit can
also cross scripts. The rule from Uyghur (`ug`) to Chinese (`zh`) works in
one direction. With only `zh` available, `fr, de, es, ug` selects `zh`.
In `fr, de, es, en, ug`, the extra preference pushes the score past the
threshold and `Match` returns `ok=false`.

Best fit scores at most 21 distinct preferences. To require prefix matches
across the whole list, import the root `intl` package and pass
`localematcher.Options{Algorithm: intl.Lookup}`.

After removing the Unicode extension, best fit matches `und`, `und-t-fr`
and `und-x-shop` only to the same identifier. If your application ships
English and French, a request for `und-t-fr` followed by `fr` selects French.

When two translations score equally for one preference, best fit chooses
the exact requested tag first, then uses the available order. For example,
if you ship `en` and `en-US`, a request for `ko` followed by
`en-US-u-nu-thai` selects `en-US`. When upgrading, recompute any cached
choices for affected preferences using the original request order.

The [experimental API](../SPECS/80-x-modules.md) ships with
[go-intl](../README.md). Pin the root module version because the API can
change as the proposal evolves.
