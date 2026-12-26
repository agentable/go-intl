package localematcher

type Algorithm int
type Maximizer func(tag string) string

const (
	AlgorithmLookup Algorithm = iota
	AlgorithmBestFit
)

const DefaultMatchingThreshold = 838

type Result struct {
	Locale     string
	DataLocale string
	Extension  string
	Distance   int
}

func normalizeMaximizer(maximizer Maximizer) Maximizer {
	if maximizer != nil {
		return maximizer
	}
	return identityMaximizer
}

func identityMaximizer(tag string) string {
	return tag
}
