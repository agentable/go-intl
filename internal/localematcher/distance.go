package localematcher

import (
	"math"
	"strings"
	"sync"
)

type languageScriptRegion struct {
	language string
	script   string
	region   string
}

type langPair struct {
	desired   string
	supported string
}

type langScriptPair struct {
	desiredLang   string
	desiredScript string
	suppLang      string
	suppScript    string
}

type languageMatchPattern struct {
	language       string
	script         string
	region         string
	regionVarBit   uint64
	excludeRegion  bool
	hasRegionVar   bool
	regionWildcard bool
}

type compiledLanguageMatchRule struct {
	desired   languageMatchPattern
	supported languageMatchPattern
	distance  int
	oneWay    bool
}

// compiledDistanceRules holds the immutable, indexed CLDR language-matching
// rules independent of any matcher's maximizer-derived paradigm set.
type compiledDistanceRules struct {
	regionMasks    map[string]uint64
	langExact      map[langPair]int
	langFallback   []compiledLanguageMatchRule
	langDefault    int
	scriptExact    map[langScriptPair]int
	scriptFallback []compiledLanguageMatchRule
	scriptDefault  int
	regionByLang   map[langPair][]compiledLanguageMatchRule
	regionFallback []compiledLanguageMatchRule
	regionDefault  int
}

type compiledLanguageMatchingProfile struct {
	paradigms map[languageScriptRegion]bool
	rules     *compiledDistanceRules
}

var defaultCompiledRules = sync.OnceValue(func() *compiledDistanceRules {
	return compileDistanceRules(&generatedLanguageMatchingProfile)
})

func compileLanguageMatchingProfile(profile languageMatchingProfile, maximizer Maximizer) compiledLanguageMatchingProfile {
	return compiledLanguageMatchingProfile{
		paradigms: compileParadigms(profile.paradigmLocales, maximizer),
		rules:     compileDistanceRules(&profile),
	}
}

func compileDefaultLanguageMatchingProfile(maximizer Maximizer) compiledLanguageMatchingProfile {
	return compiledLanguageMatchingProfile{
		paradigms: compileParadigms(generatedLanguageMatchingProfile.paradigmLocales, maximizer),
		rules:     defaultCompiledRules(),
	}
}

func compileParadigms(paradigmLocales []string, maximizer Maximizer) map[languageScriptRegion]bool {
	paradigms := make(map[languageScriptRegion]bool, len(paradigmLocales)*2)
	for _, locale := range paradigmLocales {
		for _, tag := range [...]string{locale, maximizer(locale)} {
			key := parseLanguageScriptRegion(tag)
			// A maximizer can include variants that the distance key omits.
			if key.String() == tag {
				paradigms[key] = true
			}
		}
	}
	return paradigms
}

func compileDistanceRules(profile *languageMatchingProfile) *compiledDistanceRules {
	varBits := make(map[string]uint64, len(profile.matchVariables))
	regionMasks := make(map[string]uint64, 96)
	for i, variable := range profile.matchVariables {
		if i >= 64 {
			panic("localematcher: too many match variables")
		}
		bit := uint64(1) << uint(i) // #nosec G115 -- range index is non-negative and < 64.
		varBits[variable.name] = bit
		for _, region := range variable.expandedRegions {
			regionMasks[region] |= bit
		}
	}
	out := &compiledDistanceRules{
		regionMasks:   regionMasks,
		langExact:     make(map[langPair]int, len(profile.rules)),
		langDefault:   math.MaxInt / 4,
		scriptExact:   make(map[langScriptPair]int, 64),
		scriptDefault: math.MaxInt / 4,
		regionByLang:  make(map[langPair][]compiledLanguageMatchRule, 8),
		regionDefault: math.MaxInt / 4,
	}
	langCaughtAll := false
	scriptCaughtAll := false
	regionCaughtAll := false
	for _, raw := range profile.rules {
		rule := compiledLanguageMatchRule{
			desired:   parseLanguageMatchPattern(raw.desired, varBits),
			supported: parseLanguageMatchPattern(raw.supported, varBits),
			distance:  raw.distance * 10,
			oneWay:    raw.oneWay,
		}
		switch {
		case rule.desired.script == "" && rule.supported.script == "":
			if langCaughtAll {
				continue
			}
			if rule.desired.language == "*" && rule.supported.language == "*" {
				out.langDefault = rule.distance
				langCaughtAll = true
				continue
			}
			if rule.desired.language != "*" && rule.supported.language != "*" && len(out.langFallback) == 0 {
				k := langPair{rule.desired.language, rule.supported.language}
				if _, exists := out.langExact[k]; !exists {
					out.langExact[k] = rule.distance
				}
				if !rule.oneWay {
					rev := langPair{rule.supported.language, rule.desired.language}
					if _, exists := out.langExact[rev]; !exists {
						out.langExact[rev] = rule.distance
					}
				}
			} else {
				out.langFallback = append(out.langFallback, rule)
			}
		case rule.desired.region == "" && rule.supported.region == "":
			if scriptCaughtAll {
				continue
			}
			if rule.desired.language == "*" && rule.desired.script == "*" &&
				rule.supported.language == "*" && rule.supported.script == "*" {
				out.scriptDefault = rule.distance
				scriptCaughtAll = true
				continue
			}
			if rule.desired.language != "*" && rule.desired.script != "*" &&
				rule.supported.language != "*" && rule.supported.script != "*" &&
				len(out.scriptFallback) == 0 {
				k := langScriptPair{rule.desired.language, rule.desired.script, rule.supported.language, rule.supported.script}
				if _, exists := out.scriptExact[k]; !exists {
					out.scriptExact[k] = rule.distance
				}
				if !rule.oneWay {
					rev := langScriptPair{rule.supported.language, rule.supported.script, rule.desired.language, rule.desired.script}
					if _, exists := out.scriptExact[rev]; !exists {
						out.scriptExact[rev] = rule.distance
					}
				}
			} else {
				out.scriptFallback = append(out.scriptFallback, rule)
			}
		default:
			if regionCaughtAll {
				continue
			}
			if rule.desired.language == "*" && rule.desired.script == "*" && rule.desired.regionWildcard &&
				rule.supported.language == "*" && rule.supported.script == "*" && rule.supported.regionWildcard {
				out.regionDefault = rule.distance
				regionCaughtAll = true
				continue
			}
			if rule.desired.language != "*" && rule.supported.language != "*" && len(out.regionFallback) == 0 {
				k := langPair{rule.desired.language, rule.supported.language}
				out.regionByLang[k] = append(out.regionByLang[k], rule)
				if !rule.oneWay && rule.desired.language != rule.supported.language {
					rev := langPair{rule.supported.language, rule.desired.language}
					out.regionByLang[rev] = append(out.regionByLang[rev], compiledLanguageMatchRule{
						desired:   rule.supported,
						supported: rule.desired,
						distance:  rule.distance,
						oneWay:    true,
					})
				}
			} else {
				out.regionFallback = append(out.regionFallback, rule)
			}
		}
	}
	return out
}

func (p compiledLanguageMatchingProfile) distance(desired, supported languageScriptRegion) int {
	if desired == supported {
		return 0
	}
	r := p.rules
	distance := 0
	if desired.language != supported.language {
		d := r.langDistance(desired.language, supported.language)
		if p.paradigms[languageScriptRegion{language: desired.language}] != p.paradigms[languageScriptRegion{language: supported.language}] {
			d--
		}
		distance += d
	}
	if desired.script != supported.script {
		d := r.scriptDistance(desired.language, desired.script, supported.language, supported.script)
		if p.paradigms[languageScriptRegion{language: desired.language, script: desired.script}] !=
			p.paradigms[languageScriptRegion{language: supported.language, script: supported.script}] {
			d--
		}
		distance += d
	}
	if desired.region != supported.region {
		d := r.regionDistance(desired, supported)
		if p.paradigms[desired] != p.paradigms[supported] {
			d--
		}
		distance += d
	}
	return distance
}

func (r *compiledDistanceRules) langDistance(desiredLang, supportedLang string) int {
	if d, ok := r.langExact[langPair{desiredLang, supportedLang}]; ok {
		return d
	}
	for i := range r.langFallback {
		rule := &r.langFallback[i]
		if matchesLang(desiredLang, rule.desired.language) && matchesLang(supportedLang, rule.supported.language) {
			return rule.distance
		}
		if !rule.oneWay && matchesLang(desiredLang, rule.supported.language) && matchesLang(supportedLang, rule.desired.language) {
			return rule.distance
		}
	}
	return r.langDefault
}

func (r *compiledDistanceRules) scriptDistance(dLang, dScript, sLang, sScript string) int {
	if d, ok := r.scriptExact[langScriptPair{dLang, dScript, sLang, sScript}]; ok {
		return d
	}
	for i := range r.scriptFallback {
		rule := &r.scriptFallback[i]
		if matchesLang(dLang, rule.desired.language) && matchesScript(dScript, rule.desired.script) &&
			matchesLang(sLang, rule.supported.language) && matchesScript(sScript, rule.supported.script) {
			return rule.distance
		}
		if !rule.oneWay && matchesLang(dLang, rule.supported.language) && matchesScript(dScript, rule.supported.script) &&
			matchesLang(sLang, rule.desired.language) && matchesScript(sScript, rule.desired.script) {
			return rule.distance
		}
	}
	return r.scriptDefault
}

func (r *compiledDistanceRules) regionDistance(desired, supported languageScriptRegion) int {
	if rules := r.regionByLang[langPair{desired.language, supported.language}]; len(rules) > 0 {
		dMask := r.regionMasks[desired.region]
		sMask := r.regionMasks[supported.region]
		for i := range rules {
			rule := &rules[i]
			if matchesRegionPattern(desired, dMask, &rule.desired) && matchesRegionPattern(supported, sMask, &rule.supported) {
				return rule.distance
			}
			if !rule.oneWay && matchesRegionPattern(desired, dMask, &rule.supported) && matchesRegionPattern(supported, sMask, &rule.desired) {
				return rule.distance
			}
		}
	}
	if len(r.regionFallback) > 0 {
		dMask := r.regionMasks[desired.region]
		sMask := r.regionMasks[supported.region]
		for i := range r.regionFallback {
			rule := &r.regionFallback[i]
			if matchesRegionPattern(desired, dMask, &rule.desired) && matchesRegionPattern(supported, sMask, &rule.supported) {
				return rule.distance
			}
			if !rule.oneWay && matchesRegionPattern(desired, dMask, &rule.supported) && matchesRegionPattern(supported, sMask, &rule.desired) {
				return rule.distance
			}
		}
	}
	return r.regionDefault
}

func matchesLang(lang, pattern string) bool {
	return pattern == "*" || pattern == lang
}

func matchesScript(script, pattern string) bool {
	return pattern == "*" || pattern == script
}

func matchesRegionPattern(loc languageScriptRegion, mask uint64, p *languageMatchPattern) bool {
	if p.language != "*" && p.language != loc.language {
		return false
	}
	if p.script != "*" && p.script != loc.script {
		return false
	}
	if p.regionWildcard {
		return true
	}
	if p.hasRegionVar {
		contains := (mask & p.regionVarBit) != 0
		if p.excludeRegion {
			return !contains
		}
		return contains
	}
	return p.region == loc.region
}

func parseLanguageMatchPattern(pattern string, varBits map[string]uint64) languageMatchPattern {
	lang, rest, hasRest := strings.Cut(pattern, "-")
	out := languageMatchPattern{language: lang}
	if !hasRest {
		return out
	}
	script, region, hasRegion := strings.Cut(rest, "-")
	out.script = script
	if !hasRegion {
		return out
	}
	out.region = region
	if region == "*" {
		out.regionWildcard = true
		return out
	}
	if variable, ok := strings.CutPrefix(region, "$"); ok {
		out.hasRegionVar = true
		out.excludeRegion = strings.HasPrefix(variable, "!")
		name := strings.TrimPrefix(variable, "!")
		out.regionVarBit = varBits[name]
	}
	return out
}

func parseLanguageScriptRegion(locale string) languageScriptRegion {
	language, rest, hasRest := strings.Cut(locale, "-")
	out := languageScriptRegion{language: language}
	for hasRest {
		var part string
		part, rest, hasRest = strings.Cut(rest, "-")
		switch len(part) {
		case 4:
			out.script = part
		case 2, 3:
			out.region = part
		}
	}
	return out
}

func (l languageScriptRegion) String() string {
	switch {
	case l.script == "" && l.region == "":
		return l.language
	case l.script != "" && l.region != "":
		return l.language + "-" + l.script + "-" + l.region
	case l.script != "":
		return l.language + "-" + l.script
	default:
		return l.language + "-" + l.region
	}
}
