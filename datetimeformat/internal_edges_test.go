package datetimeformat

import (
	"reflect"
	"testing"
	"time"

	intl "github.com/agentable/go-intl"
	cldrdate "github.com/agentable/go-intl/internal/cldr/date"
	"github.com/agentable/go-intl/internal/numbering"
)

func TestDateTimeFormatPatternLiteralEdges(t *testing.T) {
	t.Parallel()

	parts := appendLiteralPart(nil, "")
	if len(parts) != 0 {
		t.Fatalf("appendLiteralPart(empty) = %#v, want no part", parts)
	}
	parts = appendLiteralPart([]Part{{Type: PartLiteral, Value: "a"}}, "b")
	if len(parts) != 1 || parts[0].Value != "ab" {
		t.Fatalf("appendLiteralPart(merge) = %#v, want one merged literal", parts)
	}
	literal, rest := consumeQuotedPatternLiteral("'it''s' y")
	if literal != "it's" || rest != " y" {
		t.Fatalf("consumeQuotedPatternLiteral() = %q, %q; want it's, space-y", literal, rest)
	}
	literal, rest = consumeQuotedPatternLiteral("'unterminated")
	if literal != "unterminated" || rest != "" {
		t.Fatalf("consumeQuotedPatternLiteral(unterminated) = %q, %q", literal, rest)
	}

	format := DateTimeFormat{
		resolved:          ResolvedOptions{NumberingSystem: "latn"},
		hasHour12Resolved: true,
		hour12Resolved:    false,
		uses24Hour:        true,
		digits:            numbering.NewDigitMapper("latn"),
	}
	got := compilePatternProgram("H a").parts(&format, gregoryLocalTime(time.Date(2026, time.May, 8, 9, 0, 0, 0, time.UTC)))
	want := []Part{{Type: PartHour, Value: "9"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("formatPattern(24h day period) = %#v, want trailing literal trimmed", got)
	}

	got = compilePatternProgram("H ''m").parts(&format, gregoryLocalTime(time.Date(2026, time.May, 8, 9, 7, 0, 0, time.UTC)))
	want = []Part{
		{Type: PartHour, Value: "9"},
		{Type: PartLiteral, Value: " '"},
		{Type: PartMinute, Value: "7"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("compiled escaped quote = %#v, want %#v", got, want)
	}

	rangeProgram := compileIntervalPattern("H ''m – H ''m")
	rangeGot := rangeProgram.parts(
		&format,
		gregoryLocalTime(time.Date(2026, time.May, 8, 9, 7, 0, 0, time.UTC)),
		gregoryLocalTime(time.Date(2026, time.May, 8, 10, 8, 0, 0, time.UTC)),
	)
	for _, part := range rangeGot {
		if part.Value == "" {
			t.Fatalf("compiled interval contains empty part: %#v", rangeGot)
		}
	}

	empty := DateTimeFormat{}
	if got := empty.FormatToParts(time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC)); got != nil {
		t.Fatalf("FormatToParts() without selected pattern = %#v, want nil", got)
	}
}

func TestDateTimeStylePatternFallsBackToStandardPattern(t *testing.T) {
	t.Parallel()

	formats := &cldrdate.Patterns{
		DateTimeAtFormats: [4]string{"at-full"},
		DateTimeFormats:   [4]string{"standard-full", "standard-long", "standard-medium", "standard-short"},
	}
	if got := dateTimeStylePattern(formats, FullStyle); got != "at-full" {
		t.Fatalf("dateTimeStylePattern(full) = %q, want at-full", got)
	}
	if got := dateTimeStylePattern(formats, MediumStyle); got != "standard-medium" {
		t.Fatalf("dateTimeStylePattern(medium fallback) = %q, want standard-medium", got)
	}
}

func TestDateTimeFormatShortComponentDateTimePattern(t *testing.T) {
	t.Parallel()

	format, err := New("en-US", Options{
		Year:   TwoDigitFieldStyle,
		Month:  NumericMonthStyle,
		Day:    NumericFieldStyle,
		Hour:   NumericFieldStyle,
		Minute: TwoDigitFieldStyle,
		Hour12: new(true),
	})
	if err != nil {
		t.Fatalf("New(short date+time fields) error = %v", err)
	}
	if got := format.Format(time.Date(2026, time.May, 8, 9, 7, 0, 0, time.UTC)); got != "5/8/26, 9:07 AM" {
		t.Fatalf("Format(short date+time fields) = %q, want short connector pattern", got)
	}
}

func TestDateTimeFormatIntervalAndTimeZoneHelpers(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		field rune
		want  rune
	}{
		{field: 'L', want: 'M'},
		{field: 'e', want: 'E'},
		{field: 'c', want: 'E'},
		{field: 'H', want: 'h'},
		{field: 'K', want: 'h'},
		{field: 'k', want: 'h'},
		{field: 'b', want: 'a'},
		{field: 'B', want: 'a'},
		{field: 'Z', want: 'z'},
		{field: 'O', want: 'z'},
		{field: 'V', want: 'z'},
		{field: 'X', want: 'z'},
		{field: 'x', want: 'z'},
		{field: 'y', want: 'y'},
	} {
		if got := intervalFieldKey(tc.field); got != tc.want {
			t.Fatalf("intervalFieldKey(%q) = %q, want %q", tc.field, got, tc.want)
		}
	}

	for _, tc := range []struct {
		style TimeZoneName
		want  string
	}{
		{style: ShortTimeZoneName, want: "z"},
		{style: LongTimeZoneName, want: "zzzz"},
		{style: ShortOffsetTimeZoneName, want: "O"},
		{style: LongOffsetTimeZoneName, want: "OOOO"},
		{style: ShortGenericTimeZoneName, want: "v"},
		{style: LongGenericTimeZoneName, want: "vvvv"},
		{style: TimeZoneName("unknown"), want: "z"},
	} {
		if got := timeZonePatternField(tc.style); got != tc.want {
			t.Fatalf("timeZonePatternField(%q) = %q, want %q", tc.style, got, tc.want)
		}
	}

	if got := skipQuotedPatternLiteral("'z''z' x", 0); got != len("'z''z'") {
		t.Fatalf("skipQuotedPatternLiteral(escaped) = %d, want closing index", got)
	}
	if got := skipQuotedPatternLiteral("'unterminated", 0); got != len("'unterminated") {
		t.Fatalf("skipQuotedPatternLiteral(unterminated) = %d, want len", got)
	}
}

func TestDateTimeFormatSmallFormattingHelpers(t *testing.T) {
	t.Parallel()

	formats := &cldrdate.Patterns{
		DateFormats:     [4]string{"date-full", "date-long", "date-medium", "date-short"},
		TimeFormats:     [4]string{"time-full", "time-long", "time-medium", "time-short"},
		DateTimeFormats: [4]string{"both-full", "both-long", "both-medium", "both-short"},
	}
	if got := dateStylePattern(formats, LongStyle); got != "date-long" {
		t.Fatalf("dateStylePattern(long) = %q, want date-long", got)
	}
	if got := timeStylePattern(formats, FullStyle); got != "time-full" {
		t.Fatalf("timeStylePattern(full) = %q, want time-full", got)
	}
	if got := dateTimeStandardStylePattern(formats, ShortStyle); got != "both-short" {
		t.Fatalf("dateTimeStandardStylePattern(short) = %q, want both-short", got)
	}
	if got := dateTimeStandardStylePattern(formats, Style("unknown")); got != "" {
		t.Fatalf("dateTimeStandardStylePattern(unknown) = %q, want empty", got)
	}
	if got := fractionalSecondValue(123456789, 12); got != "123456789" {
		t.Fatalf("fractionalSecondValue(width>9) = %q, want 123456789", got)
	}

	gregorian := &cldrdate.Gregorian{}
	format := DateTimeFormat{
		resolved:  ResolvedOptions{NumberingSystem: "latn"},
		gregorian: gregorian,
		digits:    numbering.NewDigitMapper("latn"),
	}
	format.gregorian.DayPeriods.AM.Abbr = "AM"
	morning := gregoryLocalTime(time.Date(2026, time.May, 8, 9, 0, 0, 0, time.UTC))
	afternoon := gregoryLocalTime(time.Date(2026, time.May, 8, 13, 0, 0, 0, time.UTC))
	if got := dayPeriodPatternName(gregorian, 5, morning); got != "AM" {
		t.Fatalf("dayPeriodPatternName(narrow fallback) = %q, want AM", got)
	}
	if got := dayPeriodPatternName(gregorian, 4, afternoon); got != "PM" {
		t.Fatalf("dayPeriodPatternName(pm default fallback) = %q, want PM", got)
	}
	if got := flexibleDayPeriodPatternName(format.flexibleDayPeriodValue(morning), gregorian, 4, morning); got != "AM" {
		t.Fatalf("flexibleDayPeriodPatternName(fallback) = %q, want AM", got)
	}

	datePart := datePatternPart('Q', 2, morning, gregorian, format.digits)
	if datePart.Type != PartLiteral || datePart.Value != "QQ" {
		t.Fatalf("datePatternPart(unknown) = %#v, want literal QQ", datePart)
	}
	timePart, ok := format.timePatternPart('?', 2, morning)
	if !ok || timePart.Type != PartLiteral || timePart.Value != "??" {
		t.Fatalf("timePatternPart(unknown) = %#v, %v; want literal ??", timePart, ok)
	}
}

func TestDateTimeFormatFallbackRangeParts(t *testing.T) {
	t.Parallel()

	start := []Part{{Type: PartHour, Value: "9"}}
	end := []Part{{Type: PartHour, Value: "10"}}
	format := DateTimeFormat{
		rangeRecord: rangePatternRecord{
			fallback: compileRangeFallbackProgram("{1} <- {0}"),
		},
	}
	got := format.fallbackRangeParts(start, end)
	want := []RangePart{
		{Type: PartHour, Value: "10", Source: intl.EndRange},
		{Type: PartLiteral, Value: " <- ", Source: intl.Shared},
		{Type: PartHour, Value: "9", Source: intl.StartRange},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("fallbackRangeParts(custom) = %#v, want %#v", got, want)
	}

	format.rangeRecord.fallback = compileRangeFallbackProgram("")
	got = format.fallbackRangeParts(start, end)
	if joined := joinRangePartValues(got); joined != "9 – 10" {
		t.Fatalf("fallbackRangeParts(default) = %q, want 9 – 10", joined)
	}
}

func TestEscapedQuotesInPrograms(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ pattern, want string }{
		{"''H''", "'9'"}, {"''''", "''"}, {"'it''s' H", "it's 9"}, {"'H'", "H"},
	} {
		f := DateTimeFormat{resolved: ResolvedOptions{NumberingSystem: "latn"}, digits: numbering.NewDigitMapper("latn")}
		parts := compilePatternProgram(tc.pattern).parts(&f, gregoryLocalTime(time.Date(2026, time.May, 8, 9, 7, 0, 0, time.UTC)))
		got := ""
		for _, p := range parts {
			got += p.Value
		}
		if got != tc.want {
			t.Errorf("%s: %q, want %q", tc.pattern, got, tc.want)
		}
	}
	if got := normalizeConnectorLiteral(" '' at 'it''s' "); got != " ' at it's " {
		t.Errorf("connector = %q", got)
	}
	f := DateTimeFormat{resolved: ResolvedOptions{NumberingSystem: "latn"}, digits: numbering.NewDigitMapper("latn")}
	parts := compileIntervalPattern("H ''m – H ''m").parts(&f, gregoryLocalTime(time.Date(2026, time.May, 8, 9, 7, 0, 0, time.UTC)), gregoryLocalTime(time.Date(2026, time.May, 8, 10, 8, 0, 0, time.UTC)))
	got := ""
	for _, p := range parts {
		got += p.Value
	}
	if got != "9 '7 – 10 '8" {
		t.Errorf("range = %q", got)
	}
}
