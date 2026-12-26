package localematcher

import (
	"math"
	"strings"
	"sync/atomic"
)

const derivedFallbackDistancePenalty = 80

// Matcher holds per-surface locale matching indexes built from immutable
// supported locale data.
type Matcher struct {
	supported             []string
	supportedMeta         []localeDistanceMeta
	derived               []bool
	byLanguage            map[string][]int
	exact                 map[string]string
	dataLocaleByAvailable map[string]string
	maximizedByLocale     map[string]string
	maximizer             Maximizer
	distanceProfile       compiledLanguageMatchingProfile
	lastMatch             atomic.Pointer[singleMatch]
}

// singleMatch bounds reuse to one short request, independent of request history.
type singleMatch struct {
	requested string
	result    bestMatchResult
}

// NewMatcher compiles supported locale data for repeated constructor locale
// negotiation.
func NewMatcher(supported []string, maximizer Maximizer) *Matcher {
	maximizer = normalizeMaximizer(maximizer)
	available := availableLocalesFor(supported, maximizer)
	return newMatcher(available, maximizer)
}

func newMatcher(available []availableLocale, maximizer Maximizer) *Matcher {
	m := &Matcher{
		supported:             make([]string, len(available)),
		supportedMeta:         make([]localeDistanceMeta, len(available)),
		derived:               make([]bool, len(available)),
		byLanguage:            make(map[string][]int, len(available)),
		exact:                 make(map[string]string, len(available)),
		dataLocaleByAvailable: make(map[string]string, len(available)),
		maximizedByLocale:     make(map[string]string, len(available)),
		maximizer:             maximizer,
	}
	m.distanceProfile = compileDefaultLanguageMatchingProfile(m.maximizer)
	for i, loc := range available {
		noExtensionLocale, _ := removeUnicodeExtension(loc.locale)
		maximizedLocale := m.maximizer(noExtensionLocale)
		lsr := parseLanguageScriptRegion(maximizedLocale)
		m.supported[i] = loc.locale
		m.supportedMeta[i] = m.distanceProfile.metaFor(lsr)
		m.derived[i] = loc.derived
		m.byLanguage[lsr.language] = append(m.byLanguage[lsr.language], i)
		m.exact[noExtensionLocale] = loc.locale
		m.dataLocaleByAvailable[loc.locale] = loc.dataLocale
		m.maximizedByLocale[noExtensionLocale] = maximizedLocale
	}
	return m
}

func (m *Matcher) Match(requested []string, defaultLocale string, alg Algorithm) Result {
	if m == nil {
		return Result{Locale: defaultLocale, DataLocale: defaultLocale}
	}
	if alg == AlgorithmLookup {
		return m.lookup(requested, defaultLocale)
	}
	return m.bestFit(requested, defaultLocale)
}

func (m *Matcher) lookup(requested []string, defaultLocale string) Result {
	for _, loc := range requested {
		noExtensionLocale, extension := removeUnicodeExtension(loc)
		availableLocale := m.bestAvailableLocale(noExtensionLocale)
		if availableLocale != "" {
			return Result{Locale: availableLocale, DataLocale: m.dataLocale(availableLocale), Extension: extension}
		}
	}
	return m.defaultResult(defaultLocale)
}

func (m *Matcher) bestAvailableLocale(locale string) string {
	candidate := locale
	for {
		if available, ok := m.exact[candidate]; ok {
			return available
		}
		pos := truncationPosition(candidate)
		if pos < 0 {
			return ""
		}
		candidate = candidate[:pos]
	}
}

func (m *Matcher) bestFit(requested []string, defaultLocale string) Result {
	var smallRequested [4]string
	var smallExtensions [4]string
	var noExtensionRequested []string
	var requestedExtensions []string
	if len(requested) <= len(smallRequested) {
		noExtensionRequested = smallRequested[:len(requested)]
		requestedExtensions = smallExtensions[:len(requested)]
	} else {
		noExtensionRequested = make([]string, len(requested))
		requestedExtensions = make([]string, len(requested))
	}
	for i, loc := range requested {
		noExtensionLocale, extension := removeUnicodeExtension(loc)
		noExtensionRequested[i] = noExtensionLocale
		requestedExtensions[i] = extension
	}
	result := m.matchRequested(noExtensionRequested)
	if result.matchedSupported == "" {
		return m.defaultResult(defaultLocale)
	}
	noExtensionLocale, supportedExtension := removeUnicodeExtension(result.matchedSupported)
	extension := supportedExtension
	if requestedExtension := requestedExtensions[result.matchedDesiredIndex]; requestedExtension != "" {
		extension = requestedExtension
	}
	return Result{Locale: noExtensionLocale, DataLocale: m.dataLocale(noExtensionLocale), Extension: extension, Distance: result.distance}
}

func (m *Matcher) matchRequested(requested []string) bestMatchResult {
	// Exact matches already avoid maximization and distance work.
	if len(requested) != 1 || len(requested[0]) > 256 {
		return m.findBestMatch(requested, DefaultMatchingThreshold)
	}
	if original, ok := m.exact[requested[0]]; ok {
		return bestMatchResult{matchedSupported: original}
	}
	if cached := m.lastMatch.Load(); cached != nil && cached.requested == requested[0] {
		return cached.result
	}
	result := m.findBestMatch(requested, DefaultMatchingThreshold)
	m.lastMatch.Store(&singleMatch{requested: strings.Clone(requested[0]), result: result})
	return result
}

func (m *Matcher) findBestMatch(requested []string, threshold int) bestMatchResult {
	result := bestMatchResult{}
	lowestDistance := math.MaxInt
	for i, desired := range requested {
		if original, ok := m.exact[desired]; ok {
			result = bestMatchResult{matchedDesiredIndex: i, matchedSupported: original, distance: i * 40}
			if result.distance == 0 {
				return result
			}
			lowestDistance = result.distance
			break
		}
	}

	var smallMaximized [4]string
	maximizedRequested := smallMaximized[:]
	if len(requested) > len(smallMaximized) {
		maximizedRequested = make([]string, len(requested))
	}
	for i, desired := range requested {
		maximized := m.maximize(desired)
		maximizedRequested[i] = maximized
		if maximized == desired {
			continue
		}
		j := 0
		for candidate := maximized; candidate != ""; {
			if candidate != desired {
				if original, ok := m.exact[candidate]; ok {
					distance := j*10 + i*40
					if m.maximizedByLocale[candidate] == maximized {
						distance = i * 40
					}
					if distance < lowestDistance {
						lowestDistance = distance
						result = bestMatchResult{matchedDesiredIndex: i, matchedSupported: original, distance: distance}
					}
					break
				}
			}
			parent, _, found := strings.CutLast(candidate, "-")
			if !found {
				break
			}
			candidate = parent
			j++
		}
	}
	if result.matchedSupported != "" && lowestDistance == 0 {
		return result
	}

	lowestDistance = math.MaxInt
	bestSupportedIdx := 0
	rules := m.distanceProfile.rules
	for i := range requested {
		basePenalty := i * 40
		if basePenalty >= lowestDistance || basePenalty >= threshold {
			break
		}
		desiredMeta := m.distanceProfile.metaFor(parseLanguageScriptRegion(maximizedRequested[i]))
		checkCandidate := func(j int) {
			distance := m.distanceProfile.distanceMeta(desiredMeta, m.supportedMeta[j]) + basePenalty
			if m.derived[j] {
				distance += derivedFallbackDistancePenalty
			}
			if distance > lowestDistance {
				return
			}
			if distance == lowestDistance && (i != result.matchedDesiredIndex || !m.preferOnTie(requested[i], j, bestSupportedIdx)) {
				return
			}
			lowestDistance = distance
			bestSupportedIdx = j
			result = bestMatchResult{matchedDesiredIndex: i, matchedSupported: m.supported[j], distance: distance}
		}
		// Check same-language and exact-rule neighbor buckets first. Once a
		// match beats langDefault-1+basePenalty, no locale outside those
		// buckets can improve on lowestDistance.
		if len(rules.langFallback) == 0 {
			for _, j := range m.byLanguage[desiredMeta.lsr.language] {
				checkCandidate(j)
			}
			for _, neighbor := range rules.langNeighbors[desiredMeta.lsr.language] {
				for _, j := range m.byLanguage[neighbor] {
					checkCandidate(j)
				}
			}
			if rules.langDefault-1+basePenalty >= min(threshold, lowestDistance) {
				continue
			}
		}
		for j := range m.supported {
			checkCandidate(j)
		}
	}
	if lowestDistance >= threshold {
		return bestMatchResult{}
	}
	return result
}

// preferOnTie compares equal scores for one request. Maximization can erase
// distinctions between actual resources such as en and en-US.
func (m *Matcher) preferOnTie(desired string, candidate, current int) bool {
	if !m.derived[candidate] && !m.derived[current] {
		exact := m.supported[candidate] == desired
		if exact != (m.supported[current] == desired) {
			return exact
		}
	}
	return candidate < current
}

func (m *Matcher) maximize(locale string) string {
	if maximized, ok := m.maximizedByLocale[locale]; ok {
		return maximized
	}
	return m.maximizer(locale)
}

func (m *Matcher) dataLocale(availableLocale string) string {
	if dataLocale, ok := m.dataLocaleByAvailable[availableLocale]; ok {
		return dataLocale
	}
	return availableLocale
}

func (m *Matcher) defaultResult(defaultLocale string) Result {
	return Result{Locale: defaultLocale, DataLocale: m.dataLocale(defaultLocale)}
}

// NewExactMatcher compiles canonical application locales without adding
// constructor data fallbacks. Callers validate and deduplicate the input.
func NewExactMatcher(available []string, maximizer Maximizer) *Matcher {
	locales := make([]availableLocale, len(available))
	for i, loc := range available {
		locales[i] = availableLocale{locale: loc, dataLocale: loc}
	}
	return newMatcher(locales, normalizeMaximizer(maximizer))
}
