package relativetimeformat

import (
	"testing"

	cldrrelative "github.com/agentable/go-intl/internal/cldr/relativetime"
)

func TestRelativeTimeConstructorDataCompleteness(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name  string
		field cldrrelative.RelativeTimeField
	}{
		{"missing future other", cldrrelative.RelativeTimeField{Future: map[string]string{}, Past: map[string]string{"other": "{0} units ago"}}},
		{"missing past other", cldrrelative.RelativeTimeField{Future: map[string]string{"other": "in {0} units"}, Past: map[string]string{}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, err := compileField(tc.field); err == nil {
				t.Fatalf("compileField(%s) error = nil, want error", tc.name)
			}
		})
	}
	for _, tag := range cldrrelative.SupportedLocales() {
		loc, ok := cldrrelative.ResolveLocale(tag)
		if !ok {
			t.Fatalf("%s cannot resolve", tag)
		}
		for _, style := range []Style{LongStyle, ShortStyle, NarrowStyle} {
			if _, err := compileFieldsForLocale(loc, style); err != nil {
				t.Fatalf("%s %s: %v", tag, style, err)
			}
		}
	}
}
