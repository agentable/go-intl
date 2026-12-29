package currency

import (
	"sync"
	"testing"

	"github.com/agentable/go-intl/internal/cldr/codec"
	cldrlocale "github.com/agentable/go-intl/internal/cldr/locale"
	"github.com/agentable/go-intl/internal/testcontract"
	"github.com/agentable/go-intl/internal/testprocess"
)

// narrowIndexSubprocessEnv gates the narrow-index Once assertion so it runs in a
// freshly started process where no fraction or names decode has happened yet.
const narrowIndexSubprocessEnv = "GO_INTL_CURRENCY_NARROW_INDEX_SUBPROCESS"

// TestSupportedCodesDoesNotDecodeOtherBlobs asserts the narrow-index rule:
// SupportedCodes reads only the supported blob and must never trigger the
// fraction or names blob decode.
//
// The assertion runs in a fresh process so other currency-data tests cannot
// populate the package-level Once state first.
func TestSupportedCodesDoesNotDecodeOtherBlobs(t *testing.T) {
	t.Parallel()

	if !testprocess.RunInFreshProcess(t, narrowIndexSubprocessEnv) {
		return
	}
	testcontract.AssertNarrowStringIndexDoesNotLoad(t, "SupportedCodes", SupportedCodes,
		testcontract.LoadProbe{Name: "names chunks", Loaded: _currencyNamesBlob.Loaded},
		testcontract.LoadProbe{Name: "fraction blob", Loaded: func() bool { return fractions != nil }},
		testcontract.LoadProbe{Name: "names index", Loaded: func() bool { return namesByLocale != nil }},
		testcontract.LoadProbe{Name: "format blob", Loaded: func() bool { return formats != nil }},
	)
}

func TestCurrencyNamesDecodeOnlyRequestedLocales(t *testing.T) {
	t.Parallel()
	if !testprocess.RunInFreshProcess(t, "GO_INTL_CURRENCY_LOCALE_SUBPROCESS") {
		return
	}
	for i, tag := range []string{"en-US", "fr"} {
		loc, ok := cldrlocale.ResolveLocale(tag)
		if !ok {
			t.Fatalf("missing %s locale", tag)
		}
		var wg sync.WaitGroup
		for range 16 {
			wg.Go(func() {
				if name, found := CanonicalName(loc, "USD"); !found || name == "" || Symbol(loc, "USD") == "" {
					t.Errorf("missing USD name or symbol for %s", tag)
				}
			})
		}
		wg.Wait()
		decoded := namesByLocale.DecodedCount()
		if decoded != i+1 {
			t.Fatalf("decoded %d currency locales after %s, want %d", decoded, tag, i+1)
		}
	}
	loadedChunks := 0
	for i := range _currencyNamesBlob.ChunkCount() {
		if _currencyNamesBlob.ChunkLoaded(i) {
			loadedChunks++
		}
	}
	if loadedChunks == 0 || loadedChunks >= _currencyNamesBlob.ChunkCount() {
		t.Fatalf("loaded %d of %d currency chunks for 2 locales, want partial chunk inflation", loadedChunks, _currencyNamesBlob.ChunkCount())
	}
}

func TestSupportedCodesReturnsCopy(t *testing.T) {
	t.Parallel()

	testcontract.AssertStringSliceReturnsCopy(t, "SupportedCodes", SupportedCodes)
}

func TestSupportedCodesSortedAndUnique(t *testing.T) {
	t.Parallel()

	testcontract.AssertStringSliceSortedUnique(t, "SupportedCodes", SupportedCodes())
}

// TestSmokeKnownFractions is a checkout-independent smoke test: a few known ISO
// codes resolve to the fraction metadata recorded in the committed data.go,
// including the DEFAULT fallback for an unknown code. These values are
// intentionally hard-coded so a silent encoder/decoder regression fails here
// even when the FormatJS fixtures are unavailable.
func TestSmokeKnownFractions(t *testing.T) {
	t.Parallel()

	if got, want := Digits("USD"), (Data{DefaultDigits: 2}); got != want {
		t.Errorf("Digits(USD) = %+v, want %+v", got, want)
	}
	if got, want := Digits("JPY"), (Data{DefaultDigits: 0}); got != want {
		t.Errorf("Digits(JPY) = %+v, want %+v", got, want)
	}
	unknown := Digits("XXX")
	if unknown.DefaultDigits != 2 {
		t.Errorf("Digits(XXX) = %+v, want DEFAULT 2 digits", unknown)
	}
}

// TestSmokeKnownNames is a checkout-independent smoke test for the per-locale
// display name and symbol accessors, resolved through the kernel "en-US" handle.
func TestSmokeKnownNames(t *testing.T) {
	t.Parallel()

	loc, ok := cldrlocale.ResolveLocale("en-US")
	if !ok {
		t.Fatal(`ResolveLocale("en-US") = false, want true`)
	}

	if got, want := DisplayName(loc, "USD", "one"), "US dollar"; got != want {
		t.Errorf("DisplayName(USD, one) = %q, want %q", got, want)
	}
	other := DisplayName(loc, "USD", "other")
	if other == "" {
		t.Fatal("DisplayName(USD, other) = empty, want CLDR plural fallback anchor")
	}
	if got := DisplayName(loc, "USD", ""); got != other {
		t.Errorf("DisplayName(USD, empty plural) = %q, want other form %q", got, other)
	}
	if got := DisplayName(loc, "USD", "unknown"); got != other {
		t.Errorf("DisplayName(USD, unknown plural) = %q, want other form %q", got, other)
	}
	if got, found := CanonicalName(loc, "USD"); !found || got != "US Dollar" {
		t.Errorf("CanonicalName(USD) = %q, %t, want US Dollar, true", got, found)
	}
	if got, want := Symbol(loc, "USD"), "$"; got != want {
		t.Errorf("Symbol(USD) = %q, want %q", got, want)
	}
	if got, want := NarrowSymbol(loc, "JPY"), "¥"; got != want {
		t.Errorf("NarrowSymbol(JPY) = %q, want %q", got, want)
	}
	if got, want := NarrowSymbol(loc, "USD"), Symbol(loc, "USD"); got != want {
		t.Errorf("NarrowSymbol(USD) = %q, want standard symbol %q", got, want)
	}

	assertMissingCurrencyNames(t, cldrlocale.Undefined, "USD")
	assertMissingCurrencyNames(t, loc, "ZZZ")
}

func TestDecodeEmptyCurrencyName(t *testing.T) {
	t.Parallel()
	empty := codec.NewReader("\x02\x00")
	missing := codec.NewReader("\x00")
	if got := decodeCurrencyNames(&empty); got.canonical != "" || !got.hasCanonical || decodeCurrencyNames(&missing).hasCanonical {
		t.Fatal("an explicit empty name was decoded as missing")
	}
}

func TestLocaleNamesMissingCodeReturnsZeroRecord(t *testing.T) {
	t.Parallel()

	loc, ok := cldrlocale.ResolveLocale("en-US")
	if !ok {
		t.Fatal(`ResolveLocale("en-US") = false, want true`)
	}

	names := localeNames(loc, "ZZZ")
	if names != (currencyNames{}) {
		t.Fatalf("localeNames(en-US, ZZZ) = %+v, want zero currencyNames", names)
	}
}

func assertMissingCurrencyNames(t *testing.T, loc Locale, code string) {
	t.Helper()

	if got := DisplayName(loc, code, "other"); got != "" {
		t.Errorf("DisplayName(%v, %s, other) = %q, want empty", loc, code, got)
	}
	if got, found := CanonicalName(loc, code); found || got != "" {
		t.Errorf("CanonicalName(%v, %s) = %q, %t, want missing", loc, code, got, found)
	}
	if got := Symbol(loc, code); got != "" {
		t.Errorf("Symbol(%v, %s) = %q, want empty", loc, code, got)
	}
	if got := NarrowSymbol(loc, code); got != "" {
		t.Errorf("NarrowSymbol(%v, %s) = %q, want empty", loc, code, got)
	}
}
