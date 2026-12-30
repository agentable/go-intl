package intl_test

import (
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/agentable/go-intl/datetimeformat"
	"github.com/agentable/go-intl/decimal"
	"github.com/agentable/go-intl/displaynames"
	"github.com/agentable/go-intl/durationformat"
	"github.com/agentable/go-intl/listformat"
	"github.com/agentable/go-intl/locale"
	"github.com/agentable/go-intl/numberformat"
	"github.com/agentable/go-intl/pluralrules"
	"github.com/agentable/go-intl/relativetimeformat"
)

func TestConcurrentDecimalValue(t *testing.T) {
	t.Parallel()
	opts := numberformat.Options{UseGrouping: numberformat.UseGroupingFalse}
	full, err := numberformat.New("en", opts)
	if err != nil {
		t.Fatal(err)
	}
	opts.MaximumFractionDigits = new(0)
	rounded, err := numberformat.New("en", opts)
	if err != nil {
		t.Fatal(err)
	}
	rules, err := pluralrules.New("ru", pluralrules.Options{})
	if err != nil {
		t.Fatal(err)
	}

	// Cross the inline coefficient and rounding buffer boundaries.
	for _, n := range []int{21, 22, 64, 65} {
		raw := strings.Repeat("9", n) + ".501"
		value, err := decimal.Parse(raw)
		if err != nil {
			t.Fatal(err)
		}
		canonical := raw
		if n > 24 {
			canonical = "9." + strings.Repeat("9", n-1) + "501e" + strconv.Itoa(n-1)
		}
		var wg sync.WaitGroup
		start := make(chan struct{})
		for _, tc := range []struct {
			name, want string
			read       func() string
		}{
			{"format", raw, func() string { return full.Format(value) }},
			{"round", "1" + strings.Repeat("0", n), func() string { return rounded.Format(value) }},
			{"plural", "other", func() string { return rules.Select(value).String() }},
			{"append", ">" + canonical, func() string {
				out, err := value.AppendText([]byte(">"))
				if err != nil {
					t.Error(err)
				}
				got := string(out)
				clear(out)
				return got
			}},
		} {
			wg.Go(func() {
				<-start
				for range 100 {
					if got := tc.read(); got != tc.want {
						t.Errorf("%s (%d digits) = %q, want %q", tc.name, n, got, tc.want)
						return
					}
				}
			})
		}
		close(start)
		wg.Wait()
	}
}

func TestAllFormattersFormatMatchesJoinPartsAndAppendFormat(t *testing.T) {
	t.Parallel()

	locales := []string{"en-US", "fr-FR", "ar-EG", "ja-JP", "zh-Hans-CN", "ru-RU"}
	now := time.Date(2026, time.May, 8, 14, 30, 15, 250_000_000, time.UTC)
	later := now.Add(48*time.Hour + 20*time.Minute)

	for _, tag := range locales {
		t.Run(tag, func(t *testing.T) {
			t.Parallel()

			// NumberFormat
			nf, err := numberformat.New(tag, numberformat.Options{Style: numberformat.CurrencyStyle, Currency: "USD"})
			if err != nil {
				t.Fatal(err)
			}
			val := decimal.Float(-12345.67)
			gotNF := nf.Format(val)
			var b strings.Builder
			for _, p := range nf.FormatToParts(val) {
				b.WriteString(p.Value)
			}
			if b.String() != gotNF {
				t.Fatalf("numberformat: Format=%q != parts=%q", gotNF, b.String())
			}
			if app := string(nf.AppendFormat(nil, val)); app != gotNF {
				t.Fatalf("numberformat: AppendFormat=%q != Format=%q", app, gotNF)
			}

			// DateTimeFormat
			dtf, err := datetimeformat.New(tag, datetimeformat.Options{DateStyle: datetimeformat.MediumStyle, TimeStyle: datetimeformat.ShortStyle, TimeZone: "UTC"})
			if err != nil {
				t.Fatal(err)
			}
			gotDTF := dtf.Format(now)
			b.Reset()
			for _, p := range dtf.FormatToParts(now) {
				b.WriteString(p.Value)
			}
			if b.String() != gotDTF {
				t.Fatalf("datetimeformat: Format=%q != parts=%q", gotDTF, b.String())
			}
			if app := string(dtf.AppendFormat(nil, now)); app != gotDTF {
				t.Fatalf("datetimeformat: AppendFormat=%q != Format=%q", app, gotDTF)
			}
			gotRange := dtf.FormatRange(now, later)
			b.Reset()
			for _, p := range dtf.FormatRangeToParts(now, later) {
				b.WriteString(p.Value)
			}
			if b.String() != gotRange {
				t.Fatalf("datetimeformat: FormatRange=%q != parts=%q", gotRange, b.String())
			}
			if app := string(dtf.AppendFormatRange(nil, now, later)); app != gotRange {
				t.Fatalf("datetimeformat: AppendFormatRange=%q != FormatRange=%q", app, gotRange)
			}

			// ListFormat
			lf, err := listformat.New(tag, listformat.Options{Type: listformat.Conjunction, Style: listformat.LongStyle})
			if err != nil {
				t.Fatal(err)
			}
			items := []string{"Alpha", "Beta", "Gamma"}
			gotLF := lf.Format(items)
			b.Reset()
			for _, p := range lf.FormatToParts(items) {
				b.WriteString(p.Value)
			}
			if b.String() != gotLF {
				t.Fatalf("listformat: Format=%q != parts=%q", gotLF, b.String())
			}
			if app := string(lf.AppendFormat(nil, items)); app != gotLF {
				t.Fatalf("listformat: AppendFormat=%q != Format=%q", app, gotLF)
			}

			// RelativeTimeFormat
			rtf, err := relativetimeformat.New(tag, relativetimeformat.Options{Numeric: relativetimeformat.NumericAuto})
			if err != nil {
				t.Fatal(err)
			}
			gotRTF, err := rtf.Format(-3, relativetimeformat.Day)
			if err != nil {
				t.Fatal(err)
			}
			rtfParts, err := rtf.FormatToParts(-3, relativetimeformat.Day)
			if err != nil {
				t.Fatal(err)
			}
			b.Reset()
			for _, p := range rtfParts {
				b.WriteString(p.Value)
			}
			if b.String() != gotRTF {
				t.Fatalf("relativetimeformat: Format=%q != parts=%q", gotRTF, b.String())
			}
			if app, err := rtf.AppendFormat(nil, -3, relativetimeformat.Day); err != nil || string(app) != gotRTF {
				t.Fatalf("relativetimeformat: AppendFormat=%q, %v != %q", app, err, gotRTF)
			}

			// DurationFormat
			df, err := durationformat.New(tag, durationformat.Options{Style: durationformat.ShortStyle})
			if err != nil {
				t.Fatal(err)
			}
			dur := durationformat.Duration{Hours: 2, Minutes: 35, Seconds: 10}
			gotDF, err := df.Format(dur)
			if err != nil {
				t.Fatal(err)
			}
			dfParts, err := df.FormatToParts(dur)
			if err != nil {
				t.Fatal(err)
			}
			b.Reset()
			for _, p := range dfParts {
				b.WriteString(p.Value)
			}
			if b.String() != gotDF {
				t.Fatalf("durationformat: Format=%q != parts=%q", gotDF, b.String())
			}
			if app, err := df.AppendFormat(nil, dur); err != nil || string(app) != gotDF {
				t.Fatalf("durationformat: AppendFormat=%q, %v != %q", app, err, gotDF)
			}
		})
	}
}

func TestAllConstructorsConcurrentRaceStress(t *testing.T) {
	t.Parallel()

	const workers = 16
	locales := []string{"en-US", "de-DE", "zh-Hans-CN", "ar-EG", "ja-JP", "ru-RU", "fr-FR", "es-ES"}
	instant := time.Date(2026, time.May, 8, 12, 0, 0, 0, time.UTC)

	var wg sync.WaitGroup
	for w := range workers {
		wg.Go(func() {
			tag := locales[w%len(locales)]

			loc, err := locale.Parse(tag)
			if err != nil {
				t.Errorf("locale.Parse(%q): %v", tag, err)
				return
			}
			_ = loc.Maximize().Minimize().WeekInfo()

			nf, err := numberformat.New(tag, numberformat.Options{Notation: numberformat.CompactNotation})
			if err != nil {
				t.Errorf("numberformat.New(%q): %v", tag, err)
				return
			}
			_ = nf.FormatInt(12500)

			dtf, err := datetimeformat.New(tag, datetimeformat.Options{DateStyle: datetimeformat.MediumStyle, TimeZone: "America/New_York"})
			if err != nil {
				t.Errorf("datetimeformat.New(%q): %v", tag, err)
				return
			}
			_ = dtf.Format(instant)
			_ = dtf.FormatRange(instant, instant.Add(48*time.Hour))

			pr, err := pluralrules.New(tag, pluralrules.Options{Notation: pluralrules.CompactNotation})
			if err != nil {
				t.Errorf("pluralrules.New(%q): %v", tag, err)
				return
			}
			_ = pr.Select(decimal.Int(1000000))

			lf, err := listformat.New(tag, listformat.Options{})
			if err != nil {
				t.Errorf("listformat.New(%q): %v", tag, err)
				return
			}
			_ = lf.Format([]string{"a", "b", "c"})

			rtf, err := relativetimeformat.New(tag, relativetimeformat.Options{})
			if err != nil {
				t.Errorf("relativetimeformat.New(%q): %v", tag, err)
				return
			}
			if _, err := rtf.Format(-2, relativetimeformat.Day); err != nil {
				t.Errorf("relativetimeformat.Format(%q): %v", tag, err)
			}

			df, err := durationformat.New(tag, durationformat.Options{Style: durationformat.ShortStyle})
			if err != nil {
				t.Errorf("durationformat.New(%q): %v", tag, err)
				return
			}
			if _, err := df.Format(durationformat.Duration{Hours: 1, Minutes: 20}); err != nil {
				t.Errorf("durationformat.Format(%q): %v", tag, err)
			}

			dn, err := displaynames.New(tag, displaynames.Language, displaynames.Options{})
			if err != nil {
				t.Errorf("displaynames.New(%q): %v", tag, err)
				return
			}
			if _, _, err := dn.Of("zh-Hant-TW"); err != nil {
				t.Errorf("displaynames.Of(%q): %v", tag, err)
			}
		})
	}
	wg.Wait()
}

func TestConcurrentFirstDateRange(t *testing.T) {
	t.Parallel()

	opts := datetimeformat.Options{
		TimeZone: "America/New_York", NumberingSystem: "arab", Hour12: new(false),
		Hour: "numeric", Minute: "numeric", Second: "numeric", FractionalSecondDigits: 3,
	}
	start := time.Date(2025, time.November, 2, 5, 30, 0, 123_000_000, time.UTC)
	end := start.Add(time.Millisecond)
	serial := mustDateTimeFormat(t, opts)
	want := serial.FormatRange(start, end)
	wantParts := serial.FormatRangeToParts(start, end)

	shared := mustDateTimeFormat(t, opts)
	*opts.Hour12 = true
	concurrentFirstParts(t, wantParts, func() ([]datetimeformat.RangePart, error) {
		if got := shared.AppendFormatRange([]byte(">"), start, end); string(got) != ">"+want {
			t.Errorf("AppendFormatRange = %q, want %q", got, ">"+want)
		}
		return shared.FormatRangeToParts(start, end), nil
	})
}

func TestConcurrentFirstDuration(t *testing.T) {
	t.Parallel()

	opts := durationformat.Options{
		Style: durationformat.DigitalStyle, NumberingSystem: "arab", FractionalDigits: new(3),
	}
	value := durationformat.Duration{Days: 3, Hours: 5, Minutes: 27, Seconds: 9, Milliseconds: 125}
	serial := mustDurationFormat(t, opts)
	want, err := serial.Format(value)
	if err != nil {
		t.Fatal(err)
	}
	wantParts, err := serial.FormatToParts(value)
	if err != nil {
		t.Fatal(err)
	}

	shared := mustDurationFormat(t, opts)
	*opts.FractionalDigits = 0
	concurrentFirstParts(t, wantParts, func() ([]durationformat.Part, error) {
		if got, err := shared.AppendFormat([]byte(">"), value); err != nil || string(got) != ">"+want {
			t.Errorf("AppendFormat = %q, %v, want %q", got, err, ">"+want)
		}
		return shared.FormatToParts(value)
	})
}

func TestConcurrentFirstList(t *testing.T) {
	t.Parallel()

	serial := mustListFormat(t, listformat.Options{})
	for _, list := range [][]string{{""}, {"tea", "coffee", "water"}} {
		shared := mustListFormat(t, listformat.Options{})
		concurrentFirstParts(t, serial.FormatToParts(list), func() ([]listformat.Part, error) {
			return shared.FormatToParts(list), nil
		})
	}
}

func TestConcurrentFirstRelativeTime(t *testing.T) {
	t.Parallel()

	opts := relativetimeformat.Options{Numeric: relativetimeformat.NumericAuto}
	serial := mustRelativeTimeFormat(t, opts)
	for _, days := range []float64{-1, 3.5} {
		want, err := serial.FormatToParts(days, relativetimeformat.Day)
		if err != nil {
			t.Fatal(err)
		}
		shared := mustRelativeTimeFormat(t, opts)
		concurrentFirstParts(t, want, func() ([]relativetimeformat.Part, error) {
			return shared.FormatToParts(days, relativetimeformat.Day)
		})
	}
}

func TestConcurrentFirstNumberRange(t *testing.T) {
	t.Parallel()

	opts := numberformat.Options{Style: numberformat.CurrencyStyle, Currency: "USD"}
	serial := mustNumberFormat(t, opts)
	start := decimal.Int(1)
	for _, end := range []decimal.Value{start, decimal.Int(3)} {
		want, err := serial.FormatRangeToParts(start, end)
		if err != nil {
			t.Fatal(err)
		}
		shared := mustNumberFormat(t, opts)
		concurrentFirstParts(t, want, func() ([]numberformat.RangePart, error) {
			return shared.FormatRangeToParts(start, end)
		})
	}
}

func concurrentFirstParts[P comparable](t *testing.T, want []P, read func() ([]P, error)) {
	t.Helper()
	if len(want) == 0 {
		t.Fatal("expected nonempty parts to test caller ownership")
	}
	want = slices.Clone(want)
	start := make(chan struct{})
	var workers sync.WaitGroup
	for range 8 {
		workers.Go(func() {
			<-start
			first, err := read()
			if err != nil || !slices.Equal(first, want) {
				t.Errorf("first parts = %#v, %v, want %#v", first, err, want)
				return
			}
			second, err := read()
			clear(first)
			if err != nil || !slices.Equal(second, want) {
				t.Errorf("second parts after clearing first = %#v, %v, want %#v", second, err, want)
			}
			if got, err := read(); err != nil || !slices.Equal(got, want) {
				t.Errorf("subsequent parts = %#v, %v, want %#v", got, err, want)
			}
		})
	}
	close(start)
	workers.Wait()
}

func TestConcurrentPrecisionSnapshots(t *testing.T) {
	t.Parallel()
	lo, hi := 1, 2
	f := mustNumberFormat(t, numberformat.Options{MinimumFractionDigits: &lo, MaximumFractionDigits: &hi})
	pr := mustPluralRules(t, pluralrules.Options{MinimumFractionDigits: &lo, MaximumFractionDigits: &hi})
	lo, hi = 0, 0
	check := func(t *testing.T) {
		t.Helper()
		a, b := f.ResolvedOptions(), pr.ResolvedOptions()
		otherF, otherPR := f.ResolvedOptions(), pr.ResolvedOptions()
		if a.MinimumFractionDigits == nil || a.MaximumFractionDigits == nil || b.MinimumFractionDigits == nil || b.MaximumFractionDigits == nil {
			t.Fatal("missing precision")
		}
		*a.MinimumFractionDigits, *a.MaximumFractionDigits = 0, 0
		*b.MinimumFractionDigits, *b.MaximumFractionDigits = 0, 0
		clear(b.PluralCategories)
		for _, o := range []numberformat.ResolvedOptions{otherF, f.ResolvedOptions()} {
			if o.MinimumFractionDigits == nil || o.MaximumFractionDigits == nil || *o.MinimumFractionDigits != 1 || *o.MaximumFractionDigits != 2 {
				t.Errorf("number precision changed: %+v", o)
			}
		}
		for _, o := range []pluralrules.ResolvedOptions{otherPR, pr.ResolvedOptions()} {
			if o.MinimumFractionDigits == nil || o.MaximumFractionDigits == nil || *o.MinimumFractionDigits != 1 || *o.MaximumFractionDigits != 2 || !slices.Equal(o.PluralCategories, []pluralrules.Category{pluralrules.One, pluralrules.Other}) {
				t.Errorf("plural options changed: %+v", o)
			}
		}
		if f.FormatInt(1) != "1.0" || f.FormatFloat(1.256) != "1.26" || pr.SelectInt(1) != pluralrules.Other {
			t.Error("mutating the snapshot changed the formatter")
		}
	}
	check(t)
	for range 8 {
		t.Run("isolated", func(t *testing.T) { t.Parallel(); check(t) })
	}
}
