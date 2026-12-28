package numberformat

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"testing"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/internal/testcontract"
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

	for _, tc := range []struct{ data, value string }{
		{"true", "true"}, {"null", "null"}, {"-1.0e2", "-1.0e2"},
		{`"false"`, "false"}, {`"\u006eone"`, "none"}, {`""`, ""},
		{`{"key":"value"}`, "object"}, {`[1,2]`, "array"},
	} {
		t.Run(tc.data, func(t *testing.T) {
			got := UseGroupingMin2
			err := json.Unmarshal([]byte(tc.data), &got)
			if !errors.Is(err, intl.ErrInvalidValue) || got != UseGroupingMin2 {
				t.Fatalf("decoded %s to %q with error %v", tc.data, got, err)
			}
			testcontract.AssertIntlError(t, err, intl.InvalidValue, "numberformat", "useGrouping", tc.value, "")
		})
	}
}

func TestGroupingUnmarshalJSON(t *testing.T) {
	t.Parallel()

	got := UseGroupingMin2
	for _, tc := range []struct {
		data string
		want UseGrouping
	}{
		{" \tfalse\r\n", UseGroupingFalse},
		{`"\u0061uto"`, UseGroupingAuto},
	} {
		if err := got.UnmarshalJSON([]byte(tc.data)); err != nil || got != tc.want {
			t.Errorf("UnmarshalJSON(%q) = %q, %v, want %q", tc.data, got, err, tc.want)
		}
	}
	err := got.UnmarshalJSON([]byte("\u00a0false"))
	if _, ok := errors.AsType[*jsontext.SyntacticError](err); !ok || got != UseGroupingAuto {
		t.Errorf("expected invalid JSON whitespace to preserve grouping and syntax error, got %q, %v", got, err)
	}
}
