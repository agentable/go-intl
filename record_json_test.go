package intl_test

import (
	"encoding/json/v2"
	"reflect"
	"testing"
	"time"

	intl "github.com/agentable/go-intl"
	"github.com/agentable/go-intl/datetimeformat"
	"github.com/agentable/go-intl/displaynames"
	"github.com/agentable/go-intl/durationformat"
	"github.com/agentable/go-intl/internal/intltest"
	"github.com/agentable/go-intl/listformat"
	"github.com/agentable/go-intl/locale"
	"github.com/agentable/go-intl/numberformat"
	"github.com/agentable/go-intl/pluralrules"
	"github.com/agentable/go-intl/relativetimeformat"
)

func TestECMA402RecordJSONShapes(t *testing.T) {
	t.Parallel()

	loc := intltest.Locale(t, "en-US-u-nu-latn")
	if got := mustMarshalJSON(t, loc); got != `"en-US-u-nu-latn"` {
		t.Fatalf("json.Marshal(locale) = %s, want %q", got, "en-US-u-nu-latn")
	}

	hour12 := false
	defaultNumber := mustNumberFormat(t, numberformat.Options{}).ResolvedOptions()
	disabledGrouping := mustNumberFormat(t, numberformat.Options{UseGrouping: numberformat.UseGroupingFalse}).ResolvedOptions()
	significantNumber := mustNumberFormat(t, numberformat.Options{MinimumSignificantDigits: 3}).ResolvedOptions()
	defaultPlural := mustPluralRules(t, pluralrules.Options{}).ResolvedOptions()
	significantPlural := mustPluralRules(t, pluralrules.Options{MinimumSignificantDigits: 2}).ResolvedOptions()
	compactPlural := mustPluralRules(t, pluralrules.Options{
		Notation:       pluralrules.CompactNotation,
		CompactDisplay: pluralrules.LongCompactDisplay,
	}).ResolvedOptions()
	componentDateTime := mustDateTimeFormat(t, datetimeformat.Options{
		TimeZone: "UTC",
		Year:     datetimeformat.NumericFieldStyle,
		Month:    datetimeformat.ShortMonthStyle,
		Day:      datetimeformat.NumericFieldStyle,
		Hour:     datetimeformat.NumericFieldStyle,
		Hour12:   &hour12,
	}).ResolvedOptions()
	styleDateTime := mustDateTimeFormat(t, datetimeformat.Options{
		TimeZone:  "UTC",
		DateStyle: datetimeformat.MediumStyle,
		TimeStyle: datetimeformat.ShortStyle,
	}).ResolvedOptions()
	defaultDuration := mustDurationFormat(t, durationformat.Options{}).ResolvedOptions()
	fractionalDuration := mustDurationFormat(t, durationformat.Options{
		Style:            durationformat.LongStyle,
		FractionalDigits: new(2),
	}).ResolvedOptions()
	defaultList := mustListFormat(t, listformat.Options{}).ResolvedOptions()
	defaultRelativeTime := mustRelativeTimeFormat(t, relativetimeformat.Options{}).ResolvedOptions()
	regionDisplayNames := mustDisplayNames(t, displaynames.Region, displaynames.Options{}).ResolvedOptions()
	languageDisplayNames := mustDisplayNames(t, displaynames.Language, displaynames.Options{
		LanguageDisplay: displaynames.StandardLanguageDisplay,
	}).ResolvedOptions()
	rtlTextInfo := intltest.Locale(t, "ar").TextInfo()

	tests := []struct {
		name   string
		value  any
		want   map[string]any
		absent []string
	}{
		{
			name:  "number resolved options",
			value: defaultNumber,
			want: map[string]any{
				"locale":                "en",
				"minimumFractionDigits": float64(0),
				"maximumFractionDigits": float64(3),
				"trailingZeroDisplay":   "auto",
			},
			absent: []string{"currency", "unit", "minimumSignificantDigits"},
		},
		{
			name:  "number disabled grouping JSON",
			value: disabledGrouping,
			want:  map[string]any{"useGrouping": false},
		},
		{
			name:  "number significant digit resolved options",
			value: significantNumber,
			want: map[string]any{
				"minimumSignificantDigits": float64(3),
				"maximumSignificantDigits": float64(21),
			},
			absent: []string{"minimumFractionDigits", "maximumFractionDigits"},
		},
		{
			name:  "number range part",
			value: numberformat.RangePart{Type: numberformat.PartInteger, Value: "10", Source: intl.StartRange},
			want:  map[string]any{"type": "integer", "value": "10", "source": "startRange"},
		},
		{
			name:  "datetime resolved options",
			value: componentDateTime,
			want: map[string]any{
				"locale":    "en-US",
				"hourCycle": "h23",
				"hour12":    false,
				"month":     "short",
			},
			absent: []string{"weekday", "fractionalSecondDigits", "dateStyle", "timeStyle"},
		},
		{
			name:  "datetime fractional-second part",
			value: datetimeformat.Part{Type: datetimeformat.PartFractionalSecond, Value: "123"},
			want:  map[string]any{"type": "fractionalSecond", "value": "123"},
		},
		{
			name:  "datetime fractional-second range part",
			value: datetimeformat.RangePart{Type: datetimeformat.PartFractionalSecond, Value: "123", Source: intl.StartRange},
			want:  map[string]any{"type": "fractionalSecond", "value": "123", "source": "startRange"},
		},
		{
			name:  "datetime style shortcut resolved options",
			value: styleDateTime,
			want:  map[string]any{"dateStyle": "medium", "timeStyle": "short"},
			absent: []string{
				"year",
				"month",
				"day",
				"hour",
				"minute",
				"second",
			},
		},
		{
			name:  "plural resolved options",
			value: defaultPlural,
			want: map[string]any{
				"type":             "cardinal",
				"pluralCategories": []any{"one", "other"},
			},
			absent: []string{"minimumSignificantDigits", "compactDisplay"},
		},
		{
			name:  "plural significant digit resolved options",
			value: significantPlural,
			want: map[string]any{
				"minimumSignificantDigits": float64(2),
				"maximumSignificantDigits": float64(21),
			},
			absent: []string{"minimumFractionDigits", "maximumFractionDigits", "compactDisplay"},
		},
		{
			name:  "plural compact resolved options",
			value: compactPlural,
			want: map[string]any{
				"notation":                 "compact",
				"compactDisplay":           "long",
				"minimumFractionDigits":    float64(0),
				"maximumFractionDigits":    float64(0),
				"minimumSignificantDigits": float64(1),
				"maximumSignificantDigits": float64(2),
			},
		},
		{
			name:  "list part",
			value: listformat.Part{Type: listformat.PartElement, Value: "a"},
			want:  map[string]any{"type": "element", "value": "a"},
		},
		{
			name:  "list resolved options",
			value: defaultList,
			want:  map[string]any{"locale": "en", "type": "conjunction", "style": "long"},
		},
		{
			name:   "relative time part omits empty unit",
			value:  relativetimeformat.Part{Type: relativetimeformat.PartLiteral, Value: "yesterday"},
			want:   map[string]any{"type": "literal", "value": "yesterday"},
			absent: []string{"unit"},
		},
		{
			name:  "relative time resolved options",
			value: defaultRelativeTime,
			want:  map[string]any{"locale": "en", "style": "long", "numeric": "always", "numberingSystem": "latn"},
		},
		{
			name:   "duration resolved options omits fractional digits",
			value:  defaultDuration,
			want:   map[string]any{"style": "short", "millisecondsDisplay": "auto"},
			absent: []string{"fractionalDigits"},
		},
		{
			name:  "duration fractional digits resolved options",
			value: fractionalDuration,
			want:  map[string]any{"style": "long", "fractionalDigits": float64(2), "milliseconds": "long"},
		},
		{
			name: "duration record preserves int64 fields",
			value: durationformat.Duration{
				Seconds:      1,
				Milliseconds: 2,
				Microseconds: 3,
				Nanoseconds:  9_007_199_254_740_991,
			},
			want: map[string]any{
				"seconds":      float64(1),
				"milliseconds": float64(2),
				"microseconds": float64(3),
				"nanoseconds":  float64(9_007_199_254_740_991),
			},
		},
		{
			name:   "display names resolved options omits language display",
			value:  regionDisplayNames,
			want:   map[string]any{"type": "region", "fallback": "code"},
			absent: []string{"languageDisplay"},
		},
		{
			name:  "display names language resolved options includes language display",
			value: languageDisplayNames,
			want:  map[string]any{"type": "language", "languageDisplay": "standard"},
		},
		{
			name:  "week info uses ECMA weekday numbers",
			value: locale.WeekInfo{FirstDay: time.Sunday, Weekend: []time.Weekday{time.Saturday, time.Sunday}},
			want:  map[string]any{"firstDay": float64(7), "weekend": []any{float64(6), float64(7)}},
		},
		{
			name:  "text info",
			value: locale.TextInfo{Direction: locale.LTR},
			want:  map[string]any{"direction": "ltr"},
		},
		{
			name:   "text info omits unknown direction",
			value:  locale.TextInfo{},
			absent: []string{"direction"},
		},
		{
			name:  "text info from rtl locale",
			value: rtlTextInfo,
			want:  map[string]any{"direction": "rtl"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			raw := mustMarshalJSON(t, tc.value)
			var obj map[string]any
			if err := json.Unmarshal([]byte(raw), &obj); err != nil {
				t.Fatalf("json.Unmarshal(%s) = %s error = %v", tc.name, raw, err)
			}
			for key, want := range tc.want {
				got, ok := obj[key]
				if !ok {
					t.Fatalf("json.Marshal(%s) = %s, missing key %q", tc.name, raw, key)
				}
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("json.Marshal(%s)[%q] = %#v, want %#v (raw=%s)", tc.name, key, got, want, raw)
				}
			}
			for _, absent := range tc.absent {
				if val, ok := obj[absent]; ok {
					t.Fatalf("json.Marshal(%s) = %s, unexpected key %q=%#v", tc.name, raw, absent, val)
				}
			}
		})
	}
}

func TestFormattedPartUnitsJSON(t *testing.T) {
	t.Parallel()
	duration, err := durationformat.New("en", durationformat.Options{Style: durationformat.LongStyle})
	if err != nil {
		t.Fatal(err)
	}
	hours, err := duration.FormatToParts(durationformat.Duration{Hours: 1, Minutes: 2})
	if err != nil {
		t.Fatal(err)
	}
	relative, err := relativetimeformat.New("en", relativetimeformat.Options{})
	if err != nil {
		t.Fatal(err)
	}
	quarters, err := relative.FormatToParts(3, "quarters")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		parts any
		units []string
	}{
		{hours, []string{"hour", "hour", "hour", "", "minute", "minute", "minute"}},
		{quarters, []string{"", "quarter", ""}},
	} {
		data, err := json.Marshal(tc.parts)
		if err != nil {
			t.Fatal(err)
		}
		var records []map[string]string
		if err := json.Unmarshal(data, &records); err != nil {
			t.Fatal(err)
		}
		if len(records) != len(tc.units) {
			t.Fatalf("unexpected parts: %s", data)
		}
		for i, want := range tc.units {
			if unit, present := records[i]["unit"]; unit != want || present != (want != "") {
				t.Errorf("part %d in %s: unit = %q, present = %t, want %q", i, data, unit, present, want)
			}
		}
	}
}

func TestDurationJSONAcceptsCamelCaseRecord(t *testing.T) {
	t.Parallel()

	var duration durationformat.Duration
	if err := json.Unmarshal([]byte(`{"hours":1,"milliseconds":2}`), &duration); err != nil {
		t.Fatal(err)
	}
	if duration.Hours != 1 || duration.Milliseconds != 2 {
		t.Fatalf("json.Unmarshal(Duration) = %+v, want hours=1 milliseconds=2", duration)
	}
}

func mustNumberFormat(t *testing.T, opts numberformat.Options) *numberformat.NumberFormat {
	t.Helper()

	format, err := numberformat.New("en", opts)
	if err != nil {
		t.Fatalf("numberformat.New() error = %v", err)
	}
	return format
}

func mustDateTimeFormat(t *testing.T, opts datetimeformat.Options) *datetimeformat.DateTimeFormat {
	t.Helper()

	format, err := datetimeformat.New("en-US", opts)
	if err != nil {
		t.Fatalf("datetimeformat.New() error = %v", err)
	}
	return format
}

func mustPluralRules(t *testing.T, opts pluralrules.Options) *pluralrules.PluralRules {
	t.Helper()

	rules, err := pluralrules.New("en", opts)
	if err != nil {
		t.Fatalf("pluralrules.New() error = %v", err)
	}
	return rules
}

func mustListFormat(t *testing.T, opts listformat.Options) *listformat.ListFormat {
	t.Helper()

	format, err := listformat.New("en", opts)
	if err != nil {
		t.Fatalf("listformat.New() error = %v", err)
	}
	return format
}

func mustRelativeTimeFormat(t *testing.T, opts relativetimeformat.Options) *relativetimeformat.RelativeTimeFormat {
	t.Helper()

	format, err := relativetimeformat.New("en", opts)
	if err != nil {
		t.Fatalf("relativetimeformat.New() error = %v", err)
	}
	return format
}

func mustDisplayNames(t *testing.T, typ displaynames.Type, opts displaynames.Options) *displaynames.DisplayNames {
	t.Helper()

	names, err := displaynames.New("en", typ, opts)
	if err != nil {
		t.Fatalf("displaynames.New() error = %v", err)
	}
	return names
}

func mustDurationFormat(t *testing.T, opts durationformat.Options) *durationformat.DurationFormat {
	t.Helper()

	format, err := durationformat.New("en", opts)
	if err != nil {
		t.Fatalf("durationformat.New() error = %v", err)
	}
	return format
}

func mustMarshalJSON(t *testing.T, value any) string {
	t.Helper()

	data, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("json.Marshal(%T) error = %v", value, err)
	}
	return string(data)
}

func TestDurationJSONPreservesNanoseconds(t *testing.T) {
	t.Parallel()
	f := mustDurationFormat(t, durationformat.Options{Style: durationformat.DigitalStyle})
	for _, tc := range []struct {
		n    int64
		want string
	}{
		{1 << 53, "0:00:9007199.254740992"},
		{1<<53 + 1, "0:00:9007199.254740993"},
	} {
		input := durationformat.Duration{Nanoseconds: tc.n}
		data, err := json.Marshal(input)
		if err != nil {
			t.Fatal(err)
		}
		var restored durationformat.Duration
		if err := json.Unmarshal(data, &restored); err != nil || restored != input {
			t.Fatalf("round trip %s = %+v, %v, want %+v", data, restored, err, input)
		}
		if got, err := f.Format(restored); err != nil || got != tc.want {
			t.Errorf("Format(%s) = %q, %v, want %q", data, got, err, tc.want)
		}
	}
}
