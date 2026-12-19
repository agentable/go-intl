package locale

import (
	"slices"
	"strings"

	"github.com/agentable/go-intl/internal/localeid"
)

func (l *Locale) readExtensions(ext localeid.UnicodeExtension) {
	l.ext.attributes = ext.Attributes()
	keywords := ext.Keywords()
	if len(keywords) == 0 {
		return
	}
	for i := range keywords {
		if keywords[i].Value == "true" {
			keywords[i].Value = ""
		}
	}
	l.ext.keywords = keywords
}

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
