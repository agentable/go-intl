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
	maxExactSize          int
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
		supported:         make([]string, 0, len(available)),
		supportedMeta:     make([]localeDistanceMeta, 0, len(available)),
		derived:           make([]bool, 0, len(available)),
		byLanguage:        make(map[string][]int, len(available)),
		exact:             make(map[string]string, len(available)),
		maximizedByLocale: make(map[string]string, len(available)),
		maximizer:         maximizer,
	}
	m.distanceProfile = compileDefaultLanguageMatchingProfile(m.maximizer)
	for _, loc := range available {
		noExtensionLocale, _ := removeUnicodeExtension(loc.locale)
		m.addExact(noExtensionLocale, loc.locale)
		if loc.locale != loc.dataLocale {
			if m.dataLocaleByAvailable == nil {
				m.dataLocaleByAvailable = make(map[string]string, len(available))
			}
			m.dataLocaleByAvailable[loc.locale] = loc.dataLocale
		}
		if isUndWithoutBaseSubtags(noExtensionLocale) {
			continue
		}
		i := len(m.supported)
		maximizedLocale := m.maximizer(noExtensionLocale)
		lsr := parseLanguageScriptRegion(maximizedLocale)
		m.supported = append(m.supported, loc.locale)
		m.supportedMeta = append(m.supportedMeta, m.distanceProfile.metaFor(lsr))
		m.derived = append(m.derived, loc.derived)
		m.byLanguage[lsr.language] = append(m.byLanguage[lsr.language], i)
		m.maximizedByLocale[noExtensionLocale] = maximizedLocale
	}
	return m
}

func (m *Matcher) addExact(key, available string) {
	m.exact[key] = available
	m.maxExactSize = max(m.maxExactSize, len(key))
}

// MatchExact checks a single request without scoring or prefix fallback.
func (m *Matcher) MatchExact(tag string) (Result, bool) {
	if m == nil {
		return Result{}, false
	}
	base, extension := removeUnicodeExtension(tag)
	available, ok := m.exact[base]
	if !ok {
		return Result{}, false
	}
	return Result{Locale: available, DataLocale: m.dataLocale(available), Extension: extension}, true
}

func (m *Matcher) Match(requested []string, defaultLocale string, alg Algorithm) Result {
	if m == nil {
		return Result{Locale: defaultLocale, DataLocale: defaultLocale}
	}
	if alg == AlgorithmLookup || m.distanceProfile.rules == nil {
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
		// Avoid hashing every long prefix of a private-use suffix.
		if len(candidate) <= m.maxExactSize {
			if available, ok := m.exact[candidate]; ok {
				return available
			}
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
	// Only a literal first choice wins without scoring. Several resources
	// may have the same maximized identity, even at distance zero.
	if len(requested) > 0 {
		if original, ok := m.exact[requested[0]]; ok {
			return bestMatchResult{matchedSupported: original}
		}
	}
	if len(requested) != 1 || len(requested[0]) > 256 {
		return m.findBestMatch(requested, DefaultMatchingThreshold)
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
	bestSupportedIdx := 0
	rules := m.distanceProfile.rules
	for i := range requested {
		basePenalty := i * requestOrderPenalty
		if basePenalty >= lowestDistance || basePenalty >= threshold {
			break
		}
		if isUndWithoutBaseSubtags(requested[i]) {
			if exact, ok := m.exact[requested[i]]; ok {
				// The order penalty alone already beats every earlier choice.
				return bestMatchResult{matchedDesiredIndex: i, matchedSupported: exact, distance: basePenalty}
			}
			continue
		}
		desiredMeta := m.distanceProfile.metaFor(parseLanguageScriptRegion(m.maximize(requested[i])))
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
			// At equal distance an earlier available locale can still win.
			lowerBound := rules.langDefault - 1 + basePenalty
			if lowerBound >= threshold || lowerBound > lowestDistance {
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
// A fixed lookup matcher needs only the resource names, never distance rules.
func NewExactMatcher(available []string, algorithm Algorithm, maximizer Maximizer) *Matcher {
	if algorithm == AlgorithmLookup {
		m := &Matcher{exact: make(map[string]string, len(available))}
		for _, tag := range available {
			m.addExact(tag, tag)
		}
		return m
	}
	locales := make([]availableLocale, len(available))
	for i, loc := range available {
		locales[i] = availableLocale{locale: loc, dataLocale: loc}
	}
	return newMatcher(locales, normalizeMaximizer(maximizer))
}
