package relativetimeformat

import (
	"math"
	"testing"
)

func TestNumericAutoLiteralKeyCanonicalization(t *testing.T) {
	t.Parallel()

	negZero := math.Copysign(0, -1)

	tests := []struct {
		name  string
		value float64
		want  string
	}{
		{name: "float negative zero", value: negZero, want: "today"},
		{name: "float positive zero", value: 0, want: "today"},
		{name: "rounds to zero only for display", value: 0.0003, want: "in 0 days"},
		{name: "float one", value: 1, want: "tomorrow"},
		{name: "near one", value: 1.001, want: "in 1.001 days"},
		{name: "float negative one", value: -1, want: "yesterday"},
	}

	format, err := New("en-US", Options{Numeric: NumericAuto})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := format.Format(tc.value, Day)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("Format(%s, Day) = %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}

func TestNumericAutoTwoDayLiterals(t *testing.T) {
	t.Parallel()

	f, err := New("zh-Hans", Options{Numeric: NumericAuto})
	if err != nil {
		t.Fatal(err)
	}
	near := math.Nextafter(2, 3)
	assertDayParts(t, f, 2, []Part{{PartLiteral, "后天", ""}})
	assertDayParts(t, f, -2, []Part{{PartLiteral, "前天", ""}})
	assertDayParts(t, f, near, []Part{{PartInteger, "2", Day}, {PartLiteral, "天后", ""}})
	assertDayParts(t, f, -near, []Part{{PartInteger, "2", Day}, {PartLiteral, "天前", ""}})
}

func TestNumericAlwaysNegativeZeroTense(t *testing.T) {
	t.Parallel()

	format, err := New("en-US", Options{Numeric: NumericAlways})
	if err != nil {
		t.Fatal(err)
	}
	got, err := format.Format(math.Copysign(0, -1), Day)
	if err != nil {
		t.Fatal(err)
	}
	if got != "0 days ago" {
		t.Errorf("Format(-0, Day) numeric=always = %q, want %q", got, "0 days ago")
	}
}
