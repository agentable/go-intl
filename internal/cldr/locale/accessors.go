// Hand-written accessor layer for the locale kernel. It owns locale handles,
// likely subtags, preference data, and numbering defaults shared by CLDR-backed
// formatter domains.

package cldrlocale

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"github.com/agentable/go-intl/internal/localeid"
)

const worldRegion = "001"

// ResolveLocale resolves a tag to its kernel Locale handle, falling back to the
// base language subtag, or (Undefined, false) when neither is known.
func ResolveLocale(tag string) (Locale, bool) {
	localeRegistryOnce.Do(loadLocaleRegistry)
	if loc, ok := localeIndex[tag]; ok {
		return loc, true
	}
	if base, _, ok := strings.Cut(tag, "-"); ok {
		if loc, ok := localeIndex[base]; ok {
			return loc, true
		}
	}
	return Undefined, false
}

// AvailableLocales returns the kernel's available locale tags in sorted order
// (Locale index = position, "und" pinned at 0).
func AvailableLocales() []string {
	localeRegistryOnce.Do(loadLocaleRegistry)
	return slices.Clone(availableLocaleTags)
}

// IntersectSupportedLocales returns primary locales supported by every required
// locale list. It preserves primary order and returns a new slice.
func IntersectSupportedLocales(primary []string, required ...[]string) []string {
	if len(required) == 0 {
		return slices.Clone(primary)
	}
	sets := make([]map[string]bool, len(required))
	for i, locales := range required {
		set := make(map[string]bool, len(locales))
		for _, loc := range locales {
			set[loc] = true
		}
		sets[i] = set
	}
	out := make([]string, 0, len(primary))
	for _, loc := range primary {
		if supportedByAll(loc, sets) {
			out = append(out, loc)
		}
	}
	return out
}

// Maximize adds likely subtags to tag using the kernel maximize data.
func Maximize(tag string) string {
	return localeid.Maximize(tag, MaximizeSubtags)
}

// MaximizeSubtags applies the CLDR Add Likely Subtags fallback order and
// preserves subtags already supplied by the caller.
func MaximizeSubtags(language, script, region string) (lang, scr, reg string, ok bool) {
	// Unknown subtags are missing inputs to likely-subtag inference, but remain
	// explicit values in Locale identity and information getters.
	if script == "Zzzz" {
		script = ""
	}
	if region == "ZZ" {
		region = ""
	}
	langID := lookupFixedDict(_likelyLangDict.Get(), 3, language)
	scriptID := lookupFixedDict(_likelyScriptDict.Get(), 4, script)
	regionID := lookupFixedDict(_likelyRegionDict.Get(), 3, region)
	undID := lookupFixedDict(_likelyLangDict.Get(), 3, "und")

	var maxL, maxS, maxR uint32
	found := false

	// Candidate 1: language-script-region
	if langID != 0 && scriptID != 0 && regionID != 0 {
		maxL, maxS, maxR, found = lookupCompoundLikely(packLSR(langID, scriptID, regionID))
	}
	// Candidate 2: language-region
	if !found && langID != 0 && regionID != 0 {
		maxL, maxS, maxR, found = lookupCompoundLikely(packLSR(langID, 0, regionID))
	}
	// Candidate 3: language-script
	if !found && langID != 0 && scriptID != 0 {
		maxL, maxS, maxR, found = lookupCompoundLikely(packLSR(langID, scriptID, 0))
	}
	// Candidate 4: language
	if !found && langID != 0 {
		maxL, maxS, maxR, found = lookupBareLikely(langID)
	}
	// Candidate 5: und-script
	if !found && undID != 0 && scriptID != 0 && langID != undID {
		maxL, maxS, maxR, found = lookupCompoundLikely(packLSR(undID, scriptID, 0))
	}
	// Candidate 6: und-region
	if !found && undID != 0 && regionID != 0 && langID != undID {
		maxL, maxS, maxR, found = lookupCompoundLikely(packLSR(undID, 0, regionID))
	}
	// Candidate 7: und
	if !found && undID != 0 && langID != undID {
		maxL, maxS, maxR, found = lookupBareLikely(undID)
	}
	if !found {
		return "", "", "", false
	}
	lang = fixedDictAt(_likelyLangDict.Get(), 3, maxL)
	scr = fixedDictAt(_likelyScriptDict.Get(), 4, maxS)
	reg = fixedDictAt(_likelyRegionDict.Get(), 3, maxR)
	if language != "" && language != "und" {
		lang = language
	}
	if script != "" {
		scr = script
	}
	if region != "" {
		reg = region
	}
	return lang, scr, reg, true
}

func packLSR(langID, scriptID, regionID uint32) uint32 {
	return (langID << 18) | (scriptID << 9) | regionID
}

func unpackLSR(word uint32) (langID, scriptID, regionID uint32) {
	return word >> 18, (word >> 9) & 0x1ff, word & 0x1ff
}

func lookupFixedDict(dict string, width int, key string) uint32 {
	if key == "" || len(key) > width {
		return 0
	}
	lo, hi := 0, len(dict)/width
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		entry := trimZeroSlot(dict[mid*width : (mid+1)*width])
		switch {
		case entry < key:
			lo = mid + 1
		case entry > key:
			hi = mid
		default:
			return uint32(mid + 1)
		}
	}
	return 0
}

func fixedDictAt(dict string, width int, id uint32) string {
	if id == 0 {
		return ""
	}
	off := int(id-1) * width
	return trimZeroSlot(dict[off : off+width])
}

func trimZeroSlot(slot string) string {
	for len(slot) > 0 && slot[len(slot)-1] == 0 {
		slot = slot[:len(slot)-1]
	}
	return slot
}

func lookupBareLikely(langID uint32) (lang, scr, reg uint32, ok bool) {
	bare := _likelyBareTable.Get()
	off := int(langID-1) * 2
	if off+1 < len(bare) {
		s := uint32(bare[off])
		r := uint32(bare[off+1])
		if s != 0 || r != 0 {
			return langID, s, r, true
		}
	}
	return lookupCompoundLikely(packLSR(langID, 0, 0))
}

func lookupCompoundLikely(keyWord uint32) (lang, scr, reg uint32, ok bool) {
	tbl := _likelyCompoundTable.Get()
	lo, hi := 0, len(tbl)/8
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		off := mid * 8
		k := uint32(tbl[off]) | uint32(tbl[off+1])<<8 | uint32(tbl[off+2])<<16 | uint32(tbl[off+3])<<24
		switch {
		case k < keyWord:
			lo = mid + 1
		case k > keyWord:
			hi = mid
		default:
			v := uint32(tbl[off+4]) | uint32(tbl[off+5])<<8 | uint32(tbl[off+6])<<16 | uint32(tbl[off+7])<<24
			l, s, r := unpackLSR(v)
			return l, s, r, true
		}
	}
	return 0, 0, 0, false
}

// TextDirection returns the CLDR direction for script. Unknown or missing
// script metadata returns ok=false.
func TextDirection(script string) (direction string, ok bool) {
	scriptDirectionOnce.Do(loadScriptDirections)
	i, ok := slices.BinarySearchFunc(scriptDirections, script, func(row scriptDirectionRecord, target string) int {
		return cmp.Compare(row.script, target)
	})
	if !ok {
		return "", false
	}
	if scriptDirections[i].rtl {
		return "rtl", true
	}
	return "ltr", true
}

// DefaultNumberingSystem returns the default numbering system for the locale,
// defaulting to "latn" for any locale without a non-latn override.
func (l Locale) DefaultNumberingSystem() string {
	numberingOnce.Do(loadNumbering)
	if ns, ok := numberingByLocale[l]; ok {
		return ns
	}
	return "latn"
}

// HourCyclePreference checks language-region then region data for each preferred
// region in order. Missing time data uses ECMA-402's h23 fallback.
func HourCyclePreference(language string, regions ...string) []string {
	preferenceOnce.Do(loadPreferenceData)
	for _, region := range regions {
		if region == "" {
			continue
		}
		if data := hourCyclePreference[language+"-"+region]; len(data) > 0 {
			return slices.Clone(data)
		}
		if data := hourCyclePreference[region]; len(data) > 0 {
			return slices.Clone(data)
		}
	}
	return []string{"h23"}
}

// FirstDayOfWeek returns the region's first day of the week.
func FirstDayOfWeek(region string) time.Weekday {
	return weekPreferenceRecord(region).first
}

// Weekend returns the region's weekend start and end days.
func Weekend(region string) (start, end time.Weekday) {
	week := weekPreferenceRecord(region)
	return week.weekendStart, week.weekendEnd
}

// MinimalDaysInFirstWeek returns the region's minimal-days-in-first-week value.
func MinimalDaysInFirstWeek(region string) int {
	return weekPreferenceRecord(region).minDays
}

// CalendarPreference returns the region's calendar preference list, falling back
// to the world ("001") default.
func CalendarPreference(region string) []string {
	preferenceOnce.Do(loadPreferenceData)
	if data, ok := calendarPreference[region]; ok {
		return slices.Clone(data)
	}
	return slices.Clone(calendarPreference[worldRegion])
}

// HasCalendarPreference reports whether the region has an explicit calendar
// preference.
func HasCalendarPreference(region string) bool {
	preferenceOnce.Do(loadPreferenceData)
	_, ok := calendarPreference[region]
	return ok
}

// HasWeekPreference reports whether the region has explicit week data.
func HasWeekPreference(region string) bool {
	preferenceOnce.Do(loadPreferenceData)
	_, ok := weekPreferenceByRegion[region]
	return ok
}

func weekPreferenceRecord(region string) weekPreference {
	preferenceOnce.Do(loadPreferenceData)
	if data, ok := weekPreferenceByRegion[region]; ok {
		return data
	}
	return weekPreferenceByRegion[worldRegion]
}

func supportedByAll(loc string, sets []map[string]bool) bool {
	for _, set := range sets {
		if !set[loc] {
			return false
		}
	}
	return true
}
