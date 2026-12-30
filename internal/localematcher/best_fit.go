package localematcher

type bestMatchResult struct {
	matchedDesiredIndex int
	extension           string
	matchedSupported    string
	distance            int
}
