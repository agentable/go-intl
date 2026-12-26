package decimal

type inputKind uint8

const (
	decimalInput inputKind = iota
	signedInput
	unsignedInput
)

// Input is the private representation of a public decimal.Value. Keeping the
// integer constructors distinct lets formatters take their integer fast paths.
type Input struct {
	dec  Decimal
	i64  int64
	u64  uint64
	kind inputKind
}

func Signed(n int64) Input     { return Input{kind: signedInput, i64: n} }
func Unsigned(n uint64) Input  { return Input{kind: unsignedInput, u64: n} }
func (d Decimal) Input() Input { return Input{kind: decimalInput, dec: d} }

func (v Input) Int64() (int64, bool)   { return v.i64, v.kind == signedInput }
func (v Input) Uint64() (uint64, bool) { return v.u64, v.kind == unsignedInput }

// Decimal returns the mathematical value without a text round trip.
func (v Input) Decimal() Decimal {
	switch v.kind {
	case signedInput:
		return FromInt64(v.i64)
	case unsignedInput:
		return FromUint64(v.u64)
	default:
		return v.dec
	}
}
