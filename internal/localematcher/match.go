package localematcher

type Algorithm int
type Maximizer func(tag string) string

const (
	AlgorithmLookup Algorithm = iota
	AlgorithmBestFit
)

const (
	DefaultMatchingThreshold = 838
	requestOrderPenalty      = 40

	// MaxBestFitRequests counts the positions whose penalty alone is below the threshold.
	MaxBestFitRequests = 1 + (DefaultMatchingThreshold-1)/requestOrderPenalty
)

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
