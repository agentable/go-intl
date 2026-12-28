package displaynames_test

import (
	"testing"

	"github.com/agentable/go-intl/displaynames"
)

func TestDisplayNamesResolvedOptionsValueSnapshot(t *testing.T) {
	t.Parallel()

	dn, err := displaynames.New("en", displaynames.Language, displaynames.Options{LanguageDisplay: displaynames.StandardLanguageDisplay})
	if err != nil {
		t.Fatal(err)
	}
	resolved := dn.ResolvedOptions()
	if resolved.LanguageDisplay != displaynames.StandardLanguageDisplay {
		t.Fatalf("ResolvedOptions().LanguageDisplay = %q, want %q", resolved.LanguageDisplay, displaynames.StandardLanguageDisplay)
	}
	resolved.LanguageDisplay = displaynames.DialectLanguageDisplay
	if got := dn.ResolvedOptions().LanguageDisplay; got != displaynames.StandardLanguageDisplay {
		t.Fatalf("ResolvedOptions().LanguageDisplay after caller mutation = %q, want %q", got, displaynames.StandardLanguageDisplay)
	}
}
