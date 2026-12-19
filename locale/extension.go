package locale

import (
	"slices"
	"strings"

	"github.com/agentable/go-intl/internal/localeid"
)

func (e extensions) empty() bool {
	return len(e.attributes) == 0 && len(e.keywords) == 0
}

func (e extensions) keyword(key string) (string, bool) {
	for i := range e.keywords {
		if e.keywords[i].Key == key {
			return e.keywords[i].Value, true
		}
	}
	return "", false
}

func (e extensions) keywordValue(key string) string {
	v, _ := e.keyword(key)
	return v
}

func (l Locale) unicodeExtensionKeywords() []localeid.UnicodeKeyword {
	return l.ext.keywords
}

func (e *extensions) setKeyword(key, value string) {
	if value == "true" {
		value = ""
	}
	for i := range e.keywords {
		if e.keywords[i].Key == key {
			e.keywords[i].Value = value
			return
		}
	}
	e.keywords = append(e.keywords, localeid.UnicodeKeyword{Key: key, Value: value})
	if len(e.keywords) > 1 {
		slices.SortFunc(e.keywords, func(a, b localeid.UnicodeKeyword) int {
			return strings.Compare(a.Key, b.Key)
		})
	}
}
