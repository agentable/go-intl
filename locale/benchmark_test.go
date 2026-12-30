package locale

import (
	"strings"
	"testing"
)

func BenchmarkLocale_Parse(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		loc, err := Parse("en-US-u-ca-gregory-hc-h23-nu-latn")
		if err != nil {
			b.Fatal(err)
		}
		_ = loc
	}
}

func BenchmarkLocale_ParseSimple(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		loc, err := Parse("en-US")
		if err != nil {
			b.Fatal(err)
		}
		_ = loc
	}
}

func BenchmarkLocale_ParseRepeatedKeys(b *testing.B) {
	all := allUnicodeKeysTag()
	for _, key := range []string{"0a", "zz"} {
		b.Run(key, func(b *testing.B) {
			tag := all + strings.Repeat("-"+key, 8192)
			b.ReportAllocs()
			for b.Loop() {
				if _, err := Parse(tag); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkLocale_NewManyKeys(b *testing.B) {
	tag := allUnicodeKeysTag()
	b.ReportAllocs()
	for b.Loop() {
		if _, err := New(tag, Options{Calendar: "gregory"}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkLocale_New(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		loc, err := New("en-US", Options{Calendar: "gregory", HourCycle: "h23", NumberingSystem: "latn"})
		if err != nil {
			b.Fatal(err)
		}
		_ = loc
	}
}

func BenchmarkLocale_NewEmptyOptions(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, err := New("en-US-u-ca-gregory-hc-h23-nu-latn", Options{}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkLocale_Info(b *testing.B) {
	for _, tc := range []struct{ name, tag string }{
		{"keywords", "ar-u-ca-islamic-nu-arab"},
		{"longType", "ar-u-xx" + strings.Repeat("-abcdefgh", 1024)},
		{"private", "ar-x" + strings.Repeat("-abcdefgh", 1024)},
	} {
		loc := MustParse(tc.tag)
		b.Run(tc.name+"/TextInfo", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_ = loc.TextInfo()
			}
		})
		b.Run(tc.name+"/WeekInfo", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_ = loc.WeekInfo()
			}
		})
	}
}

func BenchmarkLocale_Equal_Cached(b *testing.B) {
	loc := parseLocaleForTest("en-US-u-ca-gregory-hc-h23-nu-latn")
	other := parseLocaleForTest("en-US-u-nu-latn-hc-h23-ca-gregory")
	b.ReportAllocs()
	for b.Loop() {
		_ = loc.Equal(other)
	}
}
