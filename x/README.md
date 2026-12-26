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

`Options{}` selects best fit. For prefix lookup, import the root `intl`
package and set `Algorithm: intl.Lookup`. Available locales must omit
Unicode `u` extensions. The matcher ignores these extensions on requested
tags and returns only a canonical locale from the available set.

When two translations score equally for one preference, best fit chooses
the exact requested tag first, then uses the available order. For example,
if you ship `en` and `en-US`, a request for `ko` followed by
`en-US-u-nu-thai` selects `en-US`. When upgrading, recompute any cached
choices for affected preferences using the original request order.

The [experimental API](../SPECS/80-x-modules.md) ships with
[go-intl](../README.md). Pin the root module version because the API can
change as the proposal evolves.
