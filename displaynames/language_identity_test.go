package displaynames

import (
	"testing"

	"github.com/agentable/go-intl/locale"
)

func TestLanguageCanonicalIdentity(t *testing.T) {
	t.Parallel()

	f, err := New("en", Language, Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		input string
		want  string
	}{
		{"twi", "ak"},
		{"TWI", "ak"},
		{"twi-Latn-GH", "ak-Latn-GH"},
		{"TWI-LATN-GH-EMODENG", "ak-Latn-GH-emodeng"},
		{"ak-Latn-GH-emodeng", "ak-Latn-GH-emodeng"},
		{"en-Latn", "en-Latn"},
		{"no", "no"},
		{"nb", "nb"},
		{"no-Latn-NO", "no-Latn-NO"},
		{"nb-Latn-NO", "nb-Latn-NO"},
	} {
		t.Run(tc.input, func(t *testing.T) {
			t.Parallel()

			loc, err := locale.Parse(tc.input)
			if err != nil {
				t.Fatal(err)
			}
			if got := loc.String(); got != tc.want {
				t.Fatalf("Locale identity = %q, want %q", got, tc.want)
			}
			canonical, _, ok := canonicalCode(Language, tc.input)
			if !ok || canonical != tc.want {
				t.Fatalf("DisplayNames identity = %q, %v, want %q", canonical, ok, tc.want)
			}
			got, gotOK, err := f.Of(tc.input)
			want, wantOK, wantErr := f.Of(tc.want)
			if err != nil || wantErr != nil || got != want || gotOK != wantOK {
				t.Fatalf("Of(%q) = %q, %v, %v; Of(%q) = %q, %v, %v", tc.input, got, gotOK, err, tc.want, want, wantOK, wantErr)
			}
		})
	}
}

func TestNorwegianLanguageNames(t *testing.T) {
	t.Parallel()
	f, err := New("en", Language, Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ code, want string }{{"no", "Norwegian"}, {"nb", "Norwegian Bokmål"}} {
		got, ok, err := f.Of(tc.code)
		if err != nil || !ok || got != tc.want {
			t.Errorf("Of(%q) = %q, %v, %v; want %q", tc.code, got, ok, err, tc.want)
		}
	}
}
