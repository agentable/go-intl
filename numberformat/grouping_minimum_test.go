package numberformat

import (
	"testing"

	intl "github.com/agentable/go-intl"
	pubdecimal "github.com/agentable/go-intl/decimal"
	cldrnumber "github.com/agentable/go-intl/internal/cldr/number"
)

func TestLocaleGroupingMinimum(t *testing.T) {
	t.Parallel()
	for _, tag := range []string{"es", "pl", "en", "hi"} {
		for _, policy := range []UseGrouping{UseGroupingAuto, UseGroupingAlways, UseGroupingMin2, UseGroupingFalse} {
			t.Run(tag+"/"+string(policy), func(t *testing.T) {
				t.Parallel()
				f, err := New(tag, Options{UseGrouping: policy, MaximumFractionDigits: new(0)})
				if err != nil {
					t.Fatal(err)
				}
				sep := ","
				if tag == "es" {
					sep = "."
				}
				if tag == "pl" {
					sep = "\u00a0"
				}
				for _, tc := range []struct {
					value  float64
					digits string
				}{{999, "999"}, {1000, "1000"}, {9999, "9999"}, {10000, "10000"}, {999.5, "1000"}, {9999.5, "10000"}, {123456, "123456"}} {
					want := tc.digits
					threshold := 4
					if policy == UseGroupingMin2 || policy == UseGroupingAuto && (tag == "es" || tag == "pl") {
						threshold = 5
					}
					if policy != UseGroupingFalse && len(want) >= threshold {
						if tag == "hi" && len(want) == 6 {
							want = "1,23,456"
						} else {
							want = want[:len(want)-3] + sep + want[len(want)-3:]
						}
					}
					got := f.FormatFloat(tc.value)
					if got != want {
						t.Errorf("FormatFloat(%v) = %q, want %q", tc.value, got, want)
					}
					parts := f.FormatToParts(pubdecimal.Float(tc.value))
					joined := ""
					for _, p := range parts {
						joined += p.Value
					}
					if joined != want {
						t.Errorf("parts = %q, want %q", joined, want)
					}
				}
				parts, err := f.FormatRangeToParts(pubdecimal.Int(1000), pubdecimal.Int(10000))
				if err != nil {
					t.Fatal(err)
				}
				text, err := f.FormatRange(pubdecimal.Int(1000), pubdecimal.Int(10000))
				if err != nil {
					t.Fatal(err)
				}
				joined := ""
				start, end := false, false
				for _, p := range parts {
					joined += p.Value
					start = start || p.Source == intl.StartRange
					end = end || p.Source == intl.EndRange
				}
				if joined != text || !start || !end {
					t.Fatalf("range partition = %v, text %q", parts, text)
				}
			})
		}
	}
}

func TestGroupingWithThreeDigitMinimum(t *testing.T) {
	t.Parallel()
	grouping := digitGrouping{primary: 3, secondary: 3, minimum: 3}
	symbols := cldrnumber.NumberSymbols{Group: ","}
	for _, tc := range []struct{ in, want string }{{"1000", "1000"}, {"10000", "10000"}, {"100000", "100,000"}, {"1000000", "1,000,000"}} {
		if got := partsText(appendDecimalParts(nil, tc.in, grouping, symbols)); got != tc.want {
			t.Errorf("grouping %q = %q, want %q", tc.in, got, tc.want)
		}
	}
}
