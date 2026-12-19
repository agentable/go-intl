package datetimeformat

import (
	"slices"
	"sync"

	cldrdate "github.com/agentable/go-intl/internal/cldr/date"
)

type dateLocaleData struct{}

type dateLocaleDataCacheKey struct {
	locale string
	key    string
}

var dateLocaleDataCache sync.Map

func (dateLocaleData) lookup(locale, key string) []string {
	cacheKey := dateLocaleDataCacheKey{locale: locale, key: key}
	if data, ok := dateLocaleDataCache.Load(cacheKey); ok {
		return data.([]string)
	}
	data := cldrdate.DateLocaleData{}.For(locale, key)
	actual, _ := dateLocaleDataCache.LoadOrStore(cacheKey, data)
	return actual.([]string)
}

func (d dateLocaleData) DefaultExtension(locale, key string) string {
	data := d.lookup(locale, key)
	if len(data) == 0 {
		return ""
	}
	return data[0]
}

func (d dateLocaleData) SupportsExtension(locale, key, value string) bool {
	if value == "" {
		return false
	}
	return slices.Contains(d.lookup(locale, key), value)
}

func (d dateLocaleData) For(locale, key string) []string {
	return slices.Clone(d.lookup(locale, key))
}
