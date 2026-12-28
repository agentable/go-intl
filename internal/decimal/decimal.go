package decimal

import "bytes"

const inlineDigitsCap = 24

// Decimal represents an exact ECMA-402 mathematical value: finite, infinite, or NaN.
// Finite non-zero values equal (-1)^negative × 0.d₁d₂…dₙ × 10^exp where the
// stored ASCII digits have neither leading nor trailing zeros. Zero has no
// digits and exp == 0 while still preserving negative zero via negative.
type Decimal struct {
	inline   [inlineDigitsCap]byte
	overflow []byte
	exp      int32
	n        uint8
	form     Form
	negative bool
}

type Form uint8

const (
	Finite Form = iota
	Infinite
	NaN
	NaNSignaling
)

var (
	Zero        Decimal
	NaNValue    = Decimal{form: NaN}
	PosInfinity = Decimal{form: Infinite}
	NegInfinity = Decimal{form: Infinite, negative: true}
)

func (d *Decimal) digits() []byte {
	if d.overflow != nil {
		return d.overflow
	}
	return d.inline[:d.n]
}

func (d *Decimal) digitCount() int {
	if d.overflow != nil {
		return len(d.overflow)
	}
	return int(d.n)
}

func (d *Decimal) setDigits(src []byte, exp int32) {
	// Trim leading zeros, adjusting exp accordingly.
	start := 0
	for start < len(src) && src[start] == '0' {
		start++
	}
	// Trim trailing zeros.
	end := len(src)
	for end > start && src[end-1] == '0' {
		end--
	}
	if start == end {
		d.overflow = nil
		d.n = 0
		d.exp = 0
		return
	}
	src = src[start:end]
	d.exp = exp - int32(start) // #nosec G115 -- caller bounds exponent within int32.
	copy(d.makeDigits(len(src)), src)
}

// makeDigits reserves storage for n normalized digits.
func (d *Decimal) makeDigits(n int) []byte {
	if n <= inlineDigitsCap {
		d.overflow = nil
		d.n = uint8(n) // #nosec G115 -- n is a length bounded by inlineDigitsCap.
		return d.inline[:n]
	}
	d.overflow = make([]byte, n)
	d.n = 0
	return d.overflow
}

func (d Decimal) Sign() int {
	if d.IsZero() || d.IsNaN() {
		return 0
	}
	if d.negative {
		return -1
	}
	return 1
}

func (d Decimal) IsZero() bool {
	return d.form == Finite && d.n == 0 && len(d.overflow) == 0
}

func (d Decimal) IsNaN() bool { return d.form == NaN || d.form == NaNSignaling }

func (d Decimal) IsInf() bool { return d.form == Infinite }

func (d Decimal) IsFinite() bool { return d.form == Finite }

func (d Decimal) Negative() bool { return d.negative }

// SignificantDigitCount returns the number of significant digits of a finite value (0 for zero).
func (d Decimal) SignificantDigitCount() int {
	if !d.IsFinite() {
		return 0
	}
	return d.digitCount()
}

// Exp returns the base-10 exponent of the decimal point (value = 0.digits × 10^Exp).
func (d Decimal) Exp() int32 { return d.exp }

// AppendDigits appends the trimmed significant ASCII digits of d to dst.
func (d Decimal) AppendDigits(dst []byte) []byte {
	if !d.IsFinite() {
		return dst
	}
	return append(dst, d.digits()...)
}

func (d Decimal) Cmp(other Decimal) int {
	ds, os := d.Sign(), other.Sign()
	if ds != os {
		if ds < os {
			return -1
		}
		return 1
	}
	if ds == 0 {
		return 0
	}
	var c int
	switch di, oi := d.IsInf(), other.IsInf(); {
	case di || oi:
		if di == oi {
			return 0
		}
		if di {
			c = 1
		} else {
			c = -1
		}
	case d.exp != other.exp:
		if d.exp > other.exp {
			c = 1
		} else {
			c = -1
		}
	default:
		c = bytes.Compare(d.digits(), other.digits())
	}
	return c * ds
}

// AppendString appends the plain decimal string representation of d to dst.
func (d Decimal) AppendString(dst []byte) []byte {
	if d.IsNaN() {
		return append(dst, "NaN"...)
	}
	if d.IsInf() {
		if d.negative {
			return append(dst, "-Infinity"...)
		}
		return append(dst, "Infinity"...)
	}
	if d.IsZero() {
		return append(dst, '0')
	}
	if d.negative {
		dst = append(dst, '-')
	}
	return d.AppendUnsigned(dst, 1, 0, false)
}

// AppendUnsigned appends the unsigned fixed-point representation of a finite d
// to dst with at least minInt integer digits and minFrac fractional digits.
// When stripIfInteger is true and d has no fractional digits, the fractional
// part is omitted.
func (d Decimal) AppendUnsigned(dst []byte, minInt, minFrac int, stripIfInteger bool) []byte {
	digits := d.digits()
	n := len(digits)
	e := int(d.exp)
	fd := minFrac
	if n > 0 && n-e > fd {
		fd = n - e
	}
	if fd < 0 || (stripIfInteger && n <= e) {
		fd = 0
	}
	intDigits := max(e, 1)
	for range minInt - intDigits {
		dst = append(dst, '0')
	}
	switch {
	case n == 0 || e <= 0:
		dst = append(dst, '0')
	case n >= e:
		dst = append(dst, digits[:e]...)
	default:
		dst = append(dst, digits...)
		dst = appendZeros(dst, e-n)
	}
	if fd == 0 {
		return dst
	}
	dst = append(dst, '.')
	written := 0
	if n == 0 {
		return appendZeros(dst, fd)
	}
	if e < 0 {
		leading := min(-e, fd)
		dst = appendZeros(dst, leading)
		written += leading
	}
	if lo, hi := max(e, 0), min(n, e+fd); lo < hi {
		dst = append(dst, digits[lo:hi]...)
		written += hi - lo
	}
	return appendZeros(dst, fd-written)
}

func appendZeros(dst []byte, n int) []byte {
	const zeros = "0000000000000000"
	for n >= len(zeros) {
		dst = append(dst, zeros...)
		n -= len(zeros)
	}
	if n > 0 {
		dst = append(dst, zeros[:n]...)
	}
	return dst
}

func (d Decimal) String() string {
	if d.IsNaN() {
		return "NaN"
	}
	if d.IsInf() {
		if d.negative {
			return "-Infinity"
		}
		return "Infinity"
	}
	if d.IsZero() {
		return "0"
	}
	var scratch [64]byte
	return string(d.AppendString(scratch[:0]))
}
