package datetimeformat

import (
	"sync"
	"testing"

	cldrdate "github.com/agentable/go-intl/internal/cldr/date"
)

func TestFractionalCandidatesOnDemand(t *testing.T) {
	t.Parallel()
	data := buildPatternData(&cldrdate.Patterns{})
	for i, formats := range data.fractionalTimeCandidates {
		if formats != nil {
			t.Fatalf("built %d-digit candidates before first use", i+1)
		}
	}

	var wg sync.WaitGroup
	for range 16 {
		wg.Go(func() {
			selected, _ := matchComponentPattern(BestFitFormatMatcher, skeletonOptions{FractionalSecondDigits: 2}, data.timePatternCandidates(2), nil)
			if selected.Pattern != "SS" {
				t.Errorf("two-digit pattern = %q, want SS", selected.Pattern)
			}
		})
	}
	wg.Wait()
	for i, formats := range data.fractionalTimeCandidates {
		if (formats != nil) != (i == 1) {
			t.Errorf("after two-digit request: %d-digit candidates = %d", i+1, len(formats))
		}
	}
}

func TestAvailableFormatCandidatesPreserveLocalizedTies(t *testing.T) {
	t.Parallel()
	g := &cldrdate.Patterns{AvailableFormats: map[string]string{"y": "y 'localized'", "Hms": "HH:mm:ss"}}
	candidates := availableFormatCandidates(g)
	selected, _ := matchComponentPattern(BestFitFormatMatcher, skeletonOptions{Year: NumericFieldStyle}, candidates, nil)
	if selected.Pattern != "y 'localized'" {
		t.Fatalf("selected pattern = %q", selected.Pattern)
	}
	for _, opts := range []skeletonOptions{
		{Minute: NumericFieldStyle}, {Second: NumericFieldStyle}, {DayPeriod: LongFieldStyle},
	} {
		format, _ := matchComponentPattern(BestFitFormatMatcher, opts, candidates, nil)
		if format.Hour != "" || format.Year != "" {
			t.Errorf("sparse request added fields: %#v", format)
		}
	}
}

func TestDateTimeStyleIndexFollowsStyleOrder(t *testing.T) {
	t.Parallel()

	for i, style := range dateTimeStyles {
		if got := dateTimeStyleIndex(style); got != i {
			t.Fatalf("dateTimeStyleIndex(%q) = %d, want %d", style, got, i)
		}
	}

	if got := dateTimeStyleIndex(Style("unknown")); got != defaultDateTimeStyleIndex {
		t.Fatalf("dateTimeStyleIndex(%q) = %d, want %d", Style("unknown"), got, defaultDateTimeStyleIndex)
	}
}
