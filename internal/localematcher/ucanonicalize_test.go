package localematcher

import (
	"testing"

	"github.com/agentable/go-intl/internal/localeid"
)

func TestInsertUnicodeExtensionAndCanonicalize(t *testing.T) {
	t.Parallel()

	if got := InsertUnicodeExtensionAndCanonicalize("en", nil); got != "en" {
		t.Fatalf("InsertUnicodeExtensionAndCanonicalize(en, nil) = %q, want en", got)
	}
	keywords := []localeid.UnicodeKeyword{
		{Key: "nu", Value: "arab"},
		{Key: "kn", Value: "true"},
		{Key: "ca", Value: "islamic-civil"},
	}
	got := InsertUnicodeExtensionAndCanonicalize("en", keywords)
	want := "en-u-ca-islamic-civil-kn-nu-arab"
	if got != want {
		t.Fatalf("InsertUnicodeExtensionAndCanonicalize() = %q, want %q", got, want)
	}
	got = InsertUnicodeExtensionAndCanonicalize("en-x-private", keywords)
	want = "en-u-ca-islamic-civil-kn-nu-arab-x-private"
	if got != want {
		t.Fatalf("InsertUnicodeExtensionAndCanonicalize(private) = %q, want %q", got, want)
	}
}
