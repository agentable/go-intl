package numberformat

import (
	"encoding/json/v2"
	"testing"
)

func TestResolvedGroupingJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		mode UseGrouping
		want any
		text string
	}{
		{"default", "", "auto", "1,000"},
		{"disabled", UseGroupingFalse, false, "1000"},
		{"auto", UseGroupingAuto, "auto", "1,000"},
		{"always", UseGroupingAlways, "always", "1,000"},
		{"min2", UseGroupingMin2, "min2", "1000"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			f, err := New("en", Options{UseGrouping: tc.mode})
			if err != nil {
				t.Fatal(err)
			}
			data, err := json.Marshal(f.ResolvedOptions())
			if err != nil {
				t.Fatal(err)
			}
			var decoded ResolvedOptions
			if err := json.Unmarshal(data, &decoded); err != nil {
				t.Fatal(err)
			}
			if want := f.ResolvedOptions().UseGrouping; decoded.UseGrouping != want {
				t.Errorf("decoded grouping = %q, want %q", decoded.UseGrouping, want)
			}
			var record map[string]any
			if err := json.Unmarshal(data, &record); err != nil {
				t.Fatal(err)
			}
			if got, present := record["useGrouping"]; !present || got != tc.want {
				t.Fatalf("useGrouping JSON = %T(%v), present=%v, want %T(%v)", got, got, present, tc.want, tc.want)
			}
			if got := f.FormatInt(1000); got != tc.text {
				t.Fatalf("FormatInt(1000) = %q, want %q", got, tc.text)
			}
		})
	}
}

func TestGroupingJSONRejectsInvalidStrategy(t *testing.T) {
	t.Parallel()
	for _, data := range []string{"true", "null", `"false"`, `"none"`, "1"} {
		got := UseGroupingMin2
		if err := json.Unmarshal([]byte(data), &got); err == nil || got != UseGroupingMin2 {
			t.Errorf("decoded %s to %q with error %v", data, got, err)
		}
	}
}
