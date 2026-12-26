package codegen

import (
	"cmp"
	"encoding/binary"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/agentable/go-intl/tools/gen-cldr/cldr"
	"github.com/agentable/go-intl/tools/gen-cldr/extract"
)

// encodeLocaleKernel renders the zero-init, zero-flate payload for cldrlocale.
//
// Likely subtags are stored as fixed-width sorted dictionaries + packed 2-byte
// bare-language rows + packed 8-byte compound rows so MaximizeSubtags executes
// directly over read-only data.bin bytes with zero heap allocation and zero
// startup decompression.
func encodeLocaleKernel(input RuntimeInput) (payloadOutput, error) {
	localeIndex := localeIndexMap(input.Locales)

	var locales blobEncoder
	locales.appendInlineStringSlice(input.Locales.Tags)

	langDict, scriptDict, regionDict, bareTable, compoundTable, err := encodeLikelySubtagsPacked(input.LikelySubtags.Maximize)
	if err != nil {
		return payloadOutput{}, err
	}

	var direction blobEncoder
	directionScripts := slices.Sorted(maps.Keys(input.ScriptDirections))
	appendCountedSlice(&direction, directionScripts, func(script string) {
		direction.appendInlineString(script)
		if input.ScriptDirections[script] {
			direction.appendUvarint(1)
		} else {
			direction.appendUvarint(0)
		}
	})

	var numbering blobEncoder
	numberingLocales := localeNumberingOverrideLocales(input.Numbers)
	if err := numbering.appendLocaleDeltaRecords(numberingLocales, localeIndex, func(locale string) {
		numbering.appendInlineString(input.Numbers[locale].DefaultNumberingSystem)
	}); err != nil {
		return payloadOutput{}, err
	}

	var hourCycle blobEncoder
	appendInlineStringKeyMap(&hourCycle, input.Preferences.HourCycle, func(values []string) {
		hourCycle.appendInlineStringSlice(values)
	})

	var week blobEncoder
	appendInlineStringKeyMap(&week, input.Preferences.Week, func(w cldr.WeekData) {
		week.appendUvarint(weekdayOrdinal(w.FirstDay))
		week.appendUvarint(weekdayOrdinal(w.WeekendStart))
		week.appendUvarint(weekdayOrdinal(w.WeekendEnd))
		week.appendUvarint(uint64(w.MinDays))
	})

	var calendar blobEncoder
	appendInlineStringKeyMap(&calendar, input.Preferences.Calendar, func(values []string) {
		calendar.appendInlineStringSlice(values)
	})

	return renderPayloadFiles("cldrlocale",
		payloadBlob{name: "_localeBlob", bytes: locales.bytes()},
		payloadBlob{name: "_likelyLangDict", bytes: langDict},
		payloadBlob{name: "_likelyScriptDict", bytes: scriptDict},
		payloadBlob{name: "_likelyRegionDict", bytes: regionDict},
		payloadBlob{name: "_likelyBareTable", bytes: bareTable},
		payloadBlob{name: "_likelyCompoundTable", bytes: compoundTable},
		payloadBlob{name: "_directionBlob", bytes: direction.bytes()},
		payloadBlob{name: "_numberingBlob", bytes: numbering.bytes()},
		payloadBlob{name: "_hourCycleBlob", bytes: hourCycle.bytes()},
		payloadBlob{name: "_weekBlob", bytes: week.bytes()},
		payloadBlob{name: "_calendarBlob", bytes: calendar.bytes()},
	)
}

func encodeLikelySubtagsPacked(maximize map[string]extract.SubtagTriple) (langDict, scriptDict, regionDict, bareTable, compoundTable []byte, err error) {
	langSet := make(map[string]struct{}, len(maximize))
	scriptSet := make(map[string]struct{}, 256)
	regionSet := make(map[string]struct{}, 256)

	type parsedKey struct {
		lang, script, region string
	}
	parsedKeys := make(map[string]parsedKey, len(maximize))

	for k, v := range maximize {
		pk, ok := parseLikelyKey(k)
		if !ok {
			return nil, nil, nil, nil, nil, fmt.Errorf("likelySubtags key %q outside language[-Script][-Region] grammar", k)
		}
		parsedKeys[k] = pk
		for _, l := range [...]string{pk.lang, v.Lang} {
			if l != "" {
				if len(l) > 3 {
					return nil, nil, nil, nil, nil, fmt.Errorf("likelySubtags language %q exceeds 3-byte packed slot", l)
				}
				langSet[l] = struct{}{}
			}
		}
		for _, s := range [...]string{pk.script, v.Script} {
			if s != "" {
				if len(s) != 4 {
					return nil, nil, nil, nil, nil, fmt.Errorf("likelySubtags script %q is not 4 bytes", s)
				}
				scriptSet[s] = struct{}{}
			}
		}
		for _, r := range [...]string{pk.region, v.Region} {
			if r != "" {
				if len(r) < 2 || len(r) > 3 {
					return nil, nil, nil, nil, nil, fmt.Errorf("likelySubtags region %q outside 2-3 bytes", r)
				}
				regionSet[r] = struct{}{}
			}
		}
	}

	langs := slices.Sorted(maps.Keys(langSet))
	scripts := slices.Sorted(maps.Keys(scriptSet))
	regions := slices.Sorted(maps.Keys(regionSet))

	if len(langs) > (1<<14)-1 {
		return nil, nil, nil, nil, nil, fmt.Errorf("likelySubtags has %d languages, exceeds 14-bit limit", len(langs))
	}
	if len(scripts) > 255 {
		return nil, nil, nil, nil, nil, fmt.Errorf("likelySubtags has %d scripts, exceeds 8-bit limit", len(scripts))
	}
	if len(regions) > 255 {
		return nil, nil, nil, nil, nil, fmt.Errorf("likelySubtags has %d regions, exceeds 8-bit limit", len(regions))
	}

	langIDs := make(map[string]uint32, len(langs))
	langDict = make([]byte, len(langs)*3)
	for i, l := range langs {
		langIDs[l] = uint32(i + 1)
		copy(langDict[i*3:i*3+3], l)
	}

	scriptIDs := make(map[string]uint32, len(scripts))
	scriptDict = make([]byte, len(scripts)*4)
	for i, s := range scripts {
		scriptIDs[s] = uint32(i + 1)
		copy(scriptDict[i*4:i*4+4], s)
	}

	regionIDs := make(map[string]uint32, len(regions))
	regionDict = make([]byte, len(regions)*3)
	for i, r := range regions {
		regionIDs[r] = uint32(i + 1)
		copy(regionDict[i*3:i*3+3], r)
	}

	bareTable = make([]byte, len(langs)*2)
	type compoundRow struct {
		key uint32
		val uint32
	}
	var compound []compoundRow

	packLSR := func(l, s, r uint32) uint32 {
		return (l << 18) | (s << 9) | r
	}

	for k, v := range maximize {
		pk := parsedKeys[k]
		kl := langIDs[pk.lang]
		ks := scriptIDs[pk.script]
		kr := regionIDs[pk.region]
		vl := langIDs[v.Lang]
		vs := scriptIDs[v.Script]
		vr := regionIDs[v.Region]

		if ks == 0 && kr == 0 && kl != 0 && kl == vl {
			idx := int(kl - 1)
			bareTable[idx*2] = byte(vs)
			bareTable[idx*2+1] = byte(vr)
			continue
		}
		compound = append(compound, compoundRow{
			key: packLSR(kl, ks, kr),
			val: packLSR(vl, vs, vr),
		})
	}

	slices.SortFunc(compound, func(a, b compoundRow) int {
		return cmp.Compare(a.key, b.key)
	})
	compoundTable = make([]byte, len(compound)*8)
	for i, row := range compound {
		binary.LittleEndian.PutUint32(compoundTable[i*8:i*8+4], row.key)
		binary.LittleEndian.PutUint32(compoundTable[i*8+4:i*8+8], row.val)
	}

	return langDict, scriptDict, regionDict, bareTable, compoundTable, nil
}

func parseLikelyKey(k string) (struct{ lang, script, region string }, bool) {
	var out struct{ lang, script, region string }
	parts := strings.Split(k, "-")
	if len(parts) == 0 || len(parts) > 3 {
		return out, false
	}
	out.lang = parts[0]
	for _, p := range parts[1:] {
		switch {
		case len(p) == 4 && isASCIIAlpha(p):
			if out.script != "" {
				return out, false
			}
			out.script = p
		case (len(p) == 2 && isASCIIAlpha(p)) || (len(p) == 3 && isASCIIDigits(p)):
			if out.region != "" {
				return out, false
			}
			out.region = p
		default:
			return out, false
		}
	}
	return out, true
}

func localeNumberingOverrideLocales(numbers extract.Numbers) []string {
	var locales []string
	for _, locale := range sortedLocaleKeys(numbers) {
		ns := numbers[locale].DefaultNumberingSystem
		if ns == "" || ns == "latn" {
			continue
		}
		locales = append(locales, locale)
	}
	return locales
}

func weekdayOrdinal(day string) uint64 {
	idx := slices.Index(weekdayOrder[:], day)
	if idx < 0 {
		return 0
	}
	return uint64(idx)
}

var weekdayOrder = [...]string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"}
