package intl_test

import (
	"testing"

	"github.com/agentable/go-intl/datetimeformat"
	"github.com/agentable/go-intl/numberformat"
)

func TestNumberFormatLocaleExtensionOption(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name   string
		option string
		want   string
	}{
		{"absent", "", "en-u-nu-arab"},
		{"equal", "arab", "en-u-nu-arab"},
		{"different", "latn", "en"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f, err := numberformat.New("en-u-nu-arab", numberformat.Options{NumberingSystem: tt.option})
			if err != nil {
				t.Fatal(err)
			}
			if got := f.ResolvedOptions().Locale.String(); got != tt.want {
				t.Fatalf("locale = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDateTimeFormatLocaleExtensionOptions(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name    string
		options datetimeformat.Options
		want    string
	}{
		{"absent", datetimeformat.Options{}, "en-u-ca-gregory-hc-h23-nu-arab"},
		{"equal", datetimeformat.Options{Calendar: "gregory", HourCycle: datetimeformat.H23HourCycle, NumberingSystem: "arab"}, "en-u-ca-gregory-hc-h23-nu-arab"},
		{"different numbering system", datetimeformat.Options{Calendar: "gregory", HourCycle: datetimeformat.H23HourCycle, NumberingSystem: "latn"}, "en-u-ca-gregory-hc-h23"},
		{"different hour cycle", datetimeformat.Options{Calendar: "gregory", HourCycle: datetimeformat.H12HourCycle, NumberingSystem: "arab"}, "en-u-ca-gregory-nu-arab"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			tt.options.Hour = datetimeformat.NumericFieldStyle
			tt.options.TimeZone = "UTC"
			f, err := datetimeformat.New("en-u-ca-gregory-hc-h23-nu-arab", tt.options)
			if err != nil {
				t.Fatal(err)
			}
			if got := f.ResolvedOptions().Locale.String(); got != tt.want {
				t.Fatalf("locale = %q, want %q", got, tt.want)
			}
		})
	}
}
