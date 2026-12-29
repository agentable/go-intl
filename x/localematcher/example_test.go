package localematcher_test

import (
	"fmt"

	"github.com/agentable/go-intl/locale"
	"github.com/agentable/go-intl/x/localematcher"
)

func ExampleNew() {
	available, err := locale.ParseList("en", "zh-Hans", "zh-Hant", "ja")
	if err != nil {
		panic(err)
	}
	matcher, err := localematcher.New(available, localematcher.Options{})
	if err != nil {
		panic(err)
	}
	for _, tag := range []string{"zh-HK", "zh-SG", "ko"} {
		requested, err := locale.ParseList(tag)
		if err != nil {
			panic(err)
		}
		matched, ok := matcher.Match(requested)
		if !ok {
			fmt.Println("no match")
			continue
		}
		fmt.Println(matched.String())
	}
	// Output:
	// zh-Hant
	// zh-Hans
	// no match
}

func ExampleMatcher_Match() {
	available := locale.MustParseList("en", "en-US")
	matcher, err := localematcher.New(available, localematcher.Options{})
	if err != nil {
		panic(err)
	}
	tag, ok := matcher.Match(locale.MustParseList("ko", "en-US-u-nu-thai"))
	fmt.Println(tag.String(), ok)
	// Output: en-US true
}

func ExampleMatcher_Match_catalog() {
	entries := []struct{ tag, text string }{
		{"en", "Hello"}, {"en-US", "Hi"}, {"iw", "שלום"}, {"he", "היי"},
	}
	var available locale.List
	texts := make(map[string]string)
	for _, entry := range entries {
		loc := locale.MustParse(entry.tag)
		key := loc.String()
		if _, exists := texts[key]; exists {
			continue
		}
		available = append(available, loc)
		texts[key] = entry.text
	}
	matcher, err := localematcher.New(available, localematcher.Options{})
	if err != nil {
		panic(err)
	}
	for _, request := range []string{"en-x-shop", "iw"} {
		if tag, ok := matcher.Match(locale.MustParseList(request)); ok {
			fmt.Println(tag, texts[tag.String()])
		}
	}
	// Output:
	// en Hello
	// he שלום
}
