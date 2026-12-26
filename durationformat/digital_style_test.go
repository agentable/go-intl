package durationformat_test

import (
	"testing"

	"github.com/agentable/go-intl/durationformat"
)

func TestDurationFormatResolvedDigitalDefaults(t *testing.T) {
	t.Parallel()
	df, err := durationformat.New("en", durationformat.Options{Style: durationformat.DigitalStyle})
	if err != nil {
		t.Fatalf("New err = %v", err)
	}
	got := df.ResolvedOptions()

	dateUnits := []struct {
		name    string
		style   durationformat.UnitStyle
		display durationformat.Display
	}{
		{"years", got.Years, got.YearsDisplay},
		{"months", got.Months, got.MonthsDisplay},
		{"weeks", got.Weeks, got.WeeksDisplay},
		{"days", got.Days, got.DaysDisplay},
	}
	for _, u := range dateUnits {
		if u.style != durationformat.ShortUnitStyle {
			t.Errorf("%s style = %q, want %q", u.name, u.style, durationformat.ShortUnitStyle)
		}
		if u.display != durationformat.AutoDisplay {
			t.Errorf("%s display = %q, want %q", u.name, u.display, durationformat.AutoDisplay)
		}
	}

	timeUnits := []struct {
		name      string
		style     durationformat.UnitStyle
		wantStyle durationformat.UnitStyle
		display   durationformat.Display
	}{
		{"hours", got.Hours, durationformat.NumericUnitStyle, got.HoursDisplay},
		{"minutes", got.Minutes, durationformat.TwoDigitUnitStyle, got.MinutesDisplay},
		{"seconds", got.Seconds, durationformat.TwoDigitUnitStyle, got.SecondsDisplay},
	}
	for _, u := range timeUnits {
		if u.style != u.wantStyle {
			t.Errorf("%s style = %q, want %q", u.name, u.style, u.wantStyle)
		}
		if u.display != durationformat.AlwaysDisplay {
			t.Errorf("%s display = %q, want %q", u.name, u.display, durationformat.AlwaysDisplay)
		}
	}
}

func TestDurationFormatDigitalRespectsExplicitDisplay(t *testing.T) {
	t.Parallel()
	df, err := durationformat.New("en", durationformat.Options{
		Style:        durationformat.DigitalStyle,
		Years:        durationformat.LongUnitStyle,
		YearsDisplay: durationformat.AlwaysDisplay,
	})
	if err != nil {
		t.Fatalf("New err = %v", err)
	}
	got := df.ResolvedOptions()
	if got.Years != durationformat.LongUnitStyle {
		t.Errorf("Years = %q, want long", got.Years)
	}
	if got.YearsDisplay != durationformat.AlwaysDisplay {
		t.Errorf("YearsDisplay = %q, want always", got.YearsDisplay)
	}
	if got.HoursDisplay != durationformat.AlwaysDisplay {
		t.Errorf("HoursDisplay should remain always under digital style, got %q", got.HoursDisplay)
	}
}
