package codec

import (
	"maps"
	"math"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
)

// appendUvarint mirrors the encoder the generator will eventually emit in
// tools/gen-cldr; it exists here only to build byte streams the decoder can read
// back, so the primitives are testable before the production encoder lands.
func appendUvarint(dst []byte, x uint64) []byte {
	for x >= 0x80 {
		dst = append(dst, byte(x)|0x80)
		x >>= 7
	}
	return append(dst, byte(x))
}

// appendDelta encodes a monotonically non-decreasing sequence as gaps.
func appendDelta(dst []byte, values []uint64) []byte {
	var prev uint64
	for _, v := range values {
		dst = appendUvarint(dst, v-prev)
		prev = v
	}
	return dst
}

// appendStringRef encodes an (offset, length) pair into data.
func appendStringRef(dst []byte, off, length uint64) []byte {
	dst = appendUvarint(dst, off)
	dst = appendUvarint(dst, length)
	return dst
}

func TestUvarint(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		val  uint64
	}{
		{"zero", 0},
		{"one", 1},
		{"max single byte", 127},
		{"first two byte", 128},
		{"two byte mid", 300},
		{"max uint32", math.MaxUint32},
		{"max uint64", math.MaxUint64},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			blob := string(appendUvarint(nil, tt.val))
			r := NewReader(blob)
			got := r.Uvarint()
			if got != tt.val {
				t.Errorf("Uvarint() = %d, want %d", got, tt.val)
			}
			if !r.Done() {
				t.Errorf("Done() = false after reading whole stream, pos=%d len=%d", r.Pos(), len(blob))
			}
		})
	}
}

func TestUvarintByteWidth(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		val   uint64
		width int
	}{
		{"zero one byte", 0, 1},
		{"127 one byte", 127, 1},
		{"128 two bytes", 128, 2},
		{"max uint64 ten bytes", math.MaxUint64, 10},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			blob := appendUvarint(nil, tt.val)
			if len(blob) != tt.width {
				t.Errorf("encoded width = %d, want %d", len(blob), tt.width)
			}
		})
	}
}

func TestUvarintSequence(t *testing.T) {
	t.Parallel()
	// Multiple varints packed back to back are read in order with the cursor
	// advancing across boundaries between single- and multi-byte values.
	values := []uint64{0, 1, 127, 128, 16384, math.MaxUint64, 42}
	var buf []byte
	for _, v := range values {
		buf = appendUvarint(buf, v)
	}
	r := NewReader(string(buf))
	for i, want := range values {
		if got := r.Uvarint(); got != want {
			t.Fatalf("value %d: Uvarint() = %d, want %d", i, got, want)
		}
	}
	if !r.Done() {
		t.Errorf("Done() = false after reading all values, pos=%d", r.Pos())
	}
}

func TestDelta(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		values []uint64
	}{
		{"empty", nil},
		{"single zero", []uint64{0}},
		{"single nonzero", []uint64{500}},
		{"strictly increasing", []uint64{1, 2, 3, 130, 131, 100000}},
		{"with repeats", []uint64{0, 0, 5, 5, 5, 200}},
		{"boundary gaps", []uint64{127, 255, 16383, 16384}},
		{"to max uint64", []uint64{0, math.MaxUint64}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			blob := string(appendDelta(nil, tt.values))
			r := NewReader(blob)
			d := Delta(&r)
			for i, want := range tt.values {
				if got := d.Next(); got != want {
					t.Fatalf("value %d: Next() = %d, want %d", i, got, want)
				}
			}
			if !r.Done() {
				t.Errorf("Done() = false after reading delta stream")
			}
		})
	}
}

func TestDeltaNext32(t *testing.T) {
	t.Parallel()
	// Next32 returns the same sequence as Next for 32-bit-bounded keys, narrowed
	// to uint32. The unit domain packs its pattern keys this way.
	values := []uint64{0, 1, 256, 4096, 1 << 20, math.MaxUint32}
	blob := string(appendDelta(nil, values))
	r := NewReader(blob)
	d := Delta(&r)
	for i, want := range values {
		if got := d.Next32(); uint64(got) != want {
			t.Fatalf("value %d: Next32() = %d, want %d", i, got, want)
		}
	}
	if !r.Done() {
		t.Errorf("Done() = false after reading delta stream")
	}
}

// appendZigzag mirrors the generator's signed-varint encoder so the decoder can
// be exercised before the production encoder lands.
func appendZigzag(dst []byte, v int64) []byte {
	return appendUvarint(dst, uint64((v<<1)^(v>>63)))
}

func TestZigzag(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		val  int64
	}{
		{"zero", 0},
		{"one", 1},
		{"minus one", -1},
		{"small positive", 1234567},
		{"small negative", -1234567},
		{"max int64", math.MaxInt64},
		{"min int64", math.MinInt64},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			blob := string(appendZigzag(nil, tt.val))
			r := NewReader(blob)
			if got := r.Zigzag(); got != tt.val {
				t.Errorf("Zigzag() = %d, want %d", got, tt.val)
			}
			if !r.Done() {
				t.Errorf("Done() = false after reading whole stream, pos=%d len=%d", r.Pos(), len(blob))
			}
		})
	}
}

func TestZigzagSequence(t *testing.T) {
	t.Parallel()
	values := []int64{0, -1, 1, math.MinInt64, math.MaxInt64, -42, 42}
	var buf []byte
	for _, v := range values {
		buf = appendZigzag(buf, v)
	}
	r := NewReader(string(buf))
	for i, want := range values {
		if got := r.Zigzag(); got != want {
			t.Fatalf("value %d: Zigzag() = %d, want %d", i, got, want)
		}
	}
	if !r.Done() {
		t.Errorf("Done() = false after reading all values, pos=%d", r.Pos())
	}
}

func TestStringRef(t *testing.T) {
	t.Parallel()
	const data = "undafamarzh-Hant" // und|af|am|ar|zh-Hant at offsets 0|3|5|7|9
	tests := []struct {
		name string
		off  uint64
		ln   uint64
		want string
	}{
		{"leading", 0, 3, "und"},
		{"empty at start", 0, 0, ""},
		{"middle", 3, 2, "af"},
		{"empty mid", 5, 0, ""},
		{"tail", 9, uint64(len("zh-Hant")), "zh-Hant"},
		{"whole table", 0, uint64(len(data)), data},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			blob := string(appendStringRef(nil, tt.off, tt.ln))
			r := NewReader(blob)
			got := r.StringRef(data)
			if got != tt.want {
				t.Errorf("StringRef() = %q, want %q", got, tt.want)
			}
			if !r.Done() {
				t.Errorf("Done() = false after reading ref")
			}
		})
	}
}

func TestStringRefSequence(t *testing.T) {
	t.Parallel()
	// A blob of consecutive refs into one shared data table, as a domain
	// decode.go would walk after reading a leading record count.
	const data = "deenfrjaes"
	type ref struct {
		off, ln uint64
		want    string
	}
	refs := []ref{
		{0, 2, "de"},
		{2, 2, "en"},
		{4, 2, "fr"},
		{6, 2, "ja"},
		{8, 2, "es"},
	}
	var buf []byte
	buf = appendUvarint(buf, uint64(len(refs))) // record count, per blob convention
	for _, rf := range refs {
		buf = appendStringRef(buf, rf.off, rf.ln)
	}
	r := NewReader(string(buf))
	n := r.Uvarint()
	if n != uint64(len(refs)) {
		t.Fatalf("record count = %d, want %d", n, len(refs))
	}
	for i := range n {
		got := r.StringRef(data)
		if got != refs[i].want {
			t.Errorf("ref %d: StringRef() = %q, want %q", i, got, refs[i].want)
		}
	}
	if !r.Done() {
		t.Errorf("Done() = false after reading all refs")
	}
}

func TestStringRefSlice(t *testing.T) {
	t.Parallel()
	const data = "deenfrjaes"
	refs := []struct {
		off, ln uint64
		want    string
	}{
		{0, 2, "de"},
		{2, 2, "en"},
		{4, 2, "fr"},
		{6, 2, "ja"},
		{8, 2, "es"},
	}
	want := make([]string, len(refs))
	var buf []byte
	buf = appendUvarint(buf, uint64(len(refs)))
	for i, rf := range refs {
		buf = appendStringRef(buf, rf.off, rf.ln)
		want[i] = rf.want
	}

	r := NewReader(string(buf))
	if got := r.StringRefSlice(data); !slices.Equal(got, want) {
		t.Fatalf("Reader.StringRefSlice() = %q, want %q", got, want)
	}
	if !r.Done() {
		t.Errorf("Done() = false after reading all refs")
	}
	if got := StringRefSlice(string(buf), data); !slices.Equal(got, want) {
		t.Fatalf("StringRefSlice() = %q, want %q", got, want)
	}
}

func TestStringRefSliceEmpty(t *testing.T) {
	t.Parallel()
	blob := string(appendUvarint(nil, 0))
	r := NewReader(blob)
	got := r.StringRefSlice("unused")
	if got == nil {
		t.Fatalf("Reader.StringRefSlice() returned nil, want empty slice")
	}
	if len(got) != 0 {
		t.Fatalf("Reader.StringRefSlice() len = %d, want 0", len(got))
	}
	if !r.Done() {
		t.Errorf("Done() = false after reading empty slice")
	}
	if got := StringRefSlice(blob, "unused"); got == nil {
		t.Fatalf("StringRefSlice() returned nil, want empty slice")
	}
}

func TestStringRefMap(t *testing.T) {
	t.Parallel()
	const data = "zerounooneeins"
	refs := []struct {
		keyOff, keyLen uint64
		valOff, valLen uint64
		key, val       string
	}{
		{0, 4, 4, 3, "zero", "uno"},
		{7, 3, 10, 4, "one", "eins"},
	}
	want := make(map[string]string, len(refs))
	var buf []byte
	buf = appendUvarint(buf, uint64(len(refs)))
	for _, rf := range refs {
		buf = appendStringRef(buf, rf.keyOff, rf.keyLen)
		buf = appendStringRef(buf, rf.valOff, rf.valLen)
		want[rf.key] = rf.val
	}

	r := NewReader(string(buf))
	if got := r.StringRefMap(data); !maps.Equal(got, want) {
		t.Fatalf("StringRefMap() = %q, want %q", got, want)
	}
	if !r.Done() {
		t.Errorf("Done() = false after reading all refs")
	}
}

func TestStringRefMapEmpty(t *testing.T) {
	t.Parallel()
	r := NewReader(string(appendUvarint(nil, 0)))
	if got := r.StringRefMap("unused"); got != nil {
		t.Fatalf("StringRefMap() = %q, want nil", got)
	}
	if !r.Done() {
		t.Errorf("Done() = false after reading empty map")
	}
}

func TestStringRefKeyMap(t *testing.T) {
	t.Parallel()
	const data = "enUSfrCA"
	refs := []struct {
		keyOff, keyLen uint64
		first, second  uint64
		key            string
	}{
		{0, 4, 1, 2, "enUS"},
		{4, 4, 3, 5, "frCA"},
	}
	want := make(map[string][2]uint64, len(refs))
	var buf []byte
	buf = appendUvarint(buf, uint64(len(refs)))
	for _, rf := range refs {
		buf = appendStringRef(buf, rf.keyOff, rf.keyLen)
		buf = appendUvarint(buf, rf.first)
		buf = appendUvarint(buf, rf.second)
		want[rf.key] = [2]uint64{rf.first, rf.second}
	}

	r := NewReader(string(buf))
	got := StringRefKeyMap(&r, data, func(r *Reader) [2]uint64 {
		return [2]uint64{r.Uvarint(), r.Uvarint()}
	})
	if !maps.Equal(got, want) {
		t.Fatalf("StringRefKeyMap() = %v, want %v", got, want)
	}
	if !r.Done() {
		t.Errorf("Done() = false after reading all records")
	}
}

func TestStringRefKeyMapEmpty(t *testing.T) {
	t.Parallel()
	r := NewReader(string(appendUvarint(nil, 0)))
	got := StringRefKeyMap(&r, "unused", func(r *Reader) string {
		t.Fatal("decode called for empty map")
		return ""
	})
	if got != nil {
		t.Fatalf("StringRefKeyMap() = %v, want nil", got)
	}
	if !r.Done() {
		t.Errorf("Done() = false after reading empty map")
	}
}

func TestCountedSlice(t *testing.T) {
	t.Parallel()
	const data = "enUSfrCA"
	type record struct {
		first  uint64
		second string
	}
	records := []struct {
		first        uint64
		secondOff    uint64
		secondLength uint64
		want         record
	}{
		{
			first:        1,
			secondOff:    0,
			secondLength: 4,
			want:         record{first: 1, second: "enUS"},
		},
		{
			first:        5,
			secondOff:    4,
			secondLength: 4,
			want:         record{first: 5, second: "frCA"},
		},
	}
	want := make([]record, len(records))
	var buf []byte
	buf = appendUvarint(buf, uint64(len(records)))
	for i, record := range records {
		buf = appendUvarint(buf, record.first)
		buf = appendStringRef(buf, record.secondOff, record.secondLength)
		want[i] = record.want
	}

	r := NewReader(string(buf))
	got := CountedSlice(&r, func(r *Reader) record {
		return record{
			first:  r.Uvarint(),
			second: r.StringRef(data),
		}
	})
	if !slices.Equal(got, want) {
		t.Fatalf("CountedSlice() = %v, want %v", got, want)
	}
	if !r.Done() {
		t.Errorf("Done() = false after reading all records")
	}
}

func TestCountedSliceEmpty(t *testing.T) {
	t.Parallel()
	r := NewReader(string(appendUvarint(nil, 0)))
	got := CountedSlice(&r, func(*Reader) string {
		t.Fatal("decode called for empty slice")
		return ""
	})
	if got == nil {
		t.Fatalf("CountedSlice() returned nil, want empty slice")
	}
	if len(got) != 0 {
		t.Fatalf("CountedSlice() len = %d, want 0", len(got))
	}
	if !r.Done() {
		t.Errorf("Done() = false after reading empty slice")
	}
}

func TestUint16DeltaMap(t *testing.T) {
	t.Parallel()
	const data = "enfrzh-Hant"
	type testLocale uint16
	records := []struct {
		key     uint64
		off, ln uint64
		want    string
	}{
		{2, 0, 2, "en"},
		{5, 2, 2, "fr"},
		{9, 4, uint64(len("zh-Hant")), "zh-Hant"},
	}
	want := make(map[testLocale]string, len(records))
	var buf []byte
	buf = appendUvarint(buf, uint64(len(records)))
	var prev uint64
	for _, record := range records {
		buf = appendUvarint(buf, record.key-prev)
		buf = appendStringRef(buf, record.off, record.ln)
		prev = record.key
		want[testLocale(record.key)] = record.want
	}

	r := NewReader(string(buf))
	got := Uint16DeltaMap[testLocale, string](&r, func(r *Reader) string {
		return r.StringRef(data)
	})
	if !maps.Equal(got, want) {
		t.Fatalf("Uint16DeltaMap() = %v, want %v", got, want)
	}
	if !r.Done() {
		t.Errorf("Done() = false after reading all records")
	}
}

func TestUint16DeltaMapEmpty(t *testing.T) {
	t.Parallel()
	r := NewReader(string(appendUvarint(nil, 0)))
	got := Uint16DeltaMap[uint16, string](&r, func(r *Reader) string {
		t.Fatal("decode called for empty map")
		return ""
	})
	if got == nil {
		t.Fatalf("Uint16DeltaMap() returned nil, want empty map")
	}
	if len(got) != 0 {
		t.Fatalf("Uint16DeltaMap() len = %d, want 0", len(got))
	}
	if !r.Done() {
		t.Errorf("Done() = false after reading empty map")
	}
}

func TestUint32DeltaSlice(t *testing.T) {
	t.Parallel()
	const data = "meterlitergram"
	type record struct {
		key   uint32
		value string
	}
	records := []struct {
		key     uint64
		off, ln uint64
		want    record
	}{
		{3, 0, 5, record{key: 3, value: "meter"}},
		{9, 5, 5, record{key: 9, value: "liter"}},
		{300, 10, 4, record{key: 300, value: "gram"}},
	}
	want := make([]record, len(records))
	var buf []byte
	buf = appendUvarint(buf, uint64(len(records)))
	var prev uint64
	for i, item := range records {
		buf = appendUvarint(buf, item.key-prev)
		buf = appendStringRef(buf, item.off, item.ln)
		prev = item.key
		want[i] = item.want
	}

	r := NewReader(string(buf))
	got := Uint32DeltaSlice[record](&r, func(key uint32, r *Reader) record {
		return record{key: key, value: r.StringRef(data)}
	})
	if !slices.Equal(got, want) {
		t.Fatalf("Uint32DeltaSlice() = %v, want %v", got, want)
	}
	if !r.Done() {
		t.Errorf("Done() = false after reading all records")
	}
}

func TestUint32DeltaSliceEmpty(t *testing.T) {
	t.Parallel()
	r := NewReader(string(appendUvarint(nil, 0)))
	got := Uint32DeltaSlice[string](&r, func(uint32, *Reader) string {
		t.Fatal("decode called for empty slice")
		return ""
	})
	if got == nil {
		t.Fatalf("Uint32DeltaSlice() returned nil, want empty slice")
	}
	if len(got) != 0 {
		t.Fatalf("Uint32DeltaSlice() len = %d, want 0", len(got))
	}
	if !r.Done() {
		t.Errorf("Done() = false after reading empty slice")
	}
}

func TestEmptyBlob(t *testing.T) {
	t.Parallel()
	r := NewReader("")
	if !r.Done() {
		t.Errorf("Done() = false on empty blob")
	}
	if r.Pos() != 0 {
		t.Errorf("Pos() = %d on empty blob, want 0", r.Pos())
	}
}

func TestReaderCopySemantics(t *testing.T) {
	t.Parallel()
	// Copying a Reader snapshots the cursor: advancing the copy must not move
	// the original.
	blob := string(appendUvarint(appendUvarint(nil, 10), 20))
	r := NewReader(blob)
	snapshot := r
	if got := r.Uvarint(); got != 10 {
		t.Fatalf("r.Uvarint() = %d, want 10", got)
	}
	if snapshot.Pos() != 0 {
		t.Errorf("snapshot advanced with original; Pos() = %d, want 0", snapshot.Pos())
	}
	if got := snapshot.Uvarint(); got != 10 {
		t.Errorf("snapshot.Uvarint() = %d, want 10 (independent cursor)", got)
	}
}

// mustPanic asserts that fn trips a runtime panic. The trust contract makes
// Go's bounds check the package's only runtime assertion on malformed blobs;
// these tests pin that a defect panics instead of being silently clamped.
func mustPanic(t *testing.T, name string, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s: expected bounds-check panic, got none", name)
		}
	}()
	fn()
}

func TestUvarintTruncatedPanics(t *testing.T) {
	t.Parallel()
	// A blob ending mid-varint (continuation bit set on the final byte) must
	// run the cursor past the end and panic.
	r := NewReader("\xff")
	mustPanic(t, "Uvarint on truncated stream", func() { r.Uvarint() })
}

func TestStringRefOutOfRangePanics(t *testing.T) {
	t.Parallel()
	const data = "abc"
	tests := []struct {
		name        string
		off, length uint64
	}{
		{"offset past end", 4, 1},
		{"length past end", 1, 3},
		{"offset plus length overflows", math.MaxUint64, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := NewReader(string(appendStringRef(nil, tt.off, tt.length)))
			mustPanic(t, tt.name, func() { r.StringRef(data) })
		})
	}
}

func TestLazyStrings(t *testing.T) {
	t.Parallel()

	// Build a StringRefSlice blob: two (offset, length) refs into a shared pool.
	data := "abcd"
	var blob []byte
	blob = appendUvarint(blob, 2)      // count
	blob = appendStringRef(blob, 0, 2) // "ab"
	blob = appendStringRef(blob, 2, 2) // "cd"

	lazy := NewLazyStrings(string(blob), data)
	got := lazy.Get()
	if want := []string{"ab", "cd"}; !slices.Equal(got, want) {
		t.Fatalf("Get() = %v, want %v", got, want)
	}

	// Second call returns an equal but independent (cloned) slice.
	again := lazy.Get()
	if !slices.Equal(again, got) {
		t.Fatalf("second Get() = %v, want %v", again, got)
	}
	again[0] = "mutated"
	if lazy.Get()[0] != "ab" {
		t.Fatal("Get() did not return a defensive clone")
	}
}

func appendInlineString(dst []byte, s string) []byte {
	dst = appendUvarint(dst, uint64(len(s)))
	return append(dst, s...)
}

func TestLazyLocaleTableConcurrentAndEmpty(t *testing.T) {
	t.Parallel()

	// Empty table: Loaded() becomes true after first access.
	empty := NewLazyLocaleTable[uint16, string](
		string(appendUvarint(nil, 0)),
		func() string { return "" },
		func() string { return "" },
		func(r *Reader, _ string) string { return r.InlineString() },
	)
	if empty.Loaded() {
		t.Fatal("empty table Loaded() = true before access")
	}
	if _, ok := empty.Get(0); ok {
		t.Fatal("empty table Get(0) = true, want false")
	}
	if !empty.Loaded() {
		t.Fatal("empty table Loaded() = false after Get")
	}
	if got := empty.DecodedCount(); got != 0 {
		t.Fatalf("empty table DecodedCount() = %d, want 0", got)
	}

	// Shared-span table exercised concurrently across Get, Keys, Loaded, Decoded, DecodedCount.
	payload := appendInlineString(nil, "alpha")
	betaOff := uint64(len(payload))
	payload = appendInlineString(payload, "beta")

	var index []byte
	index = appendUvarint(index, 3)
	// loc 1 -> alpha
	index = appendUvarint(index, 1)
	index = appendUvarint(index, 0)
	index = appendUvarint(index, betaOff)
	// loc 2 -> shares span with loc 1
	index = appendUvarint(index, 1)
	index = appendUvarint(index, 0)
	index = appendUvarint(index, betaOff)
	// loc 5 -> beta
	index = appendUvarint(index, 3)
	index = appendUvarint(index, betaOff)
	index = appendUvarint(index, uint64(len(payload))-betaOff)

	var decodeCalls atomic.Int32
	table := NewLazyLocaleTable[uint16, string](
		string(index),
		func() string { return string(payload) },
		func() string { return "" },
		func(r *Reader, _ string) string {
			decodeCalls.Add(1)
			return r.InlineString()
		},
	)

	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			_ = table.Loaded()
			_ = table.Decoded(1)
			_ = table.DecodedCount()
			if v, ok := table.Get(1); !ok || v != "alpha" {
				t.Errorf("Get(1) = (%q, %v), want (alpha, true)", v, ok)
			}
			if v, ok := table.Get(2); !ok || v != "alpha" {
				t.Errorf("Get(2) = (%q, %v), want (alpha, true)", v, ok)
			}
			_ = table.Keys()
			_ = table.Decoded(2)
			_ = table.DecodedCount()
		})
	}
	wg.Wait()

	if !table.Loaded() || !table.Decoded(1) || !table.Decoded(2) || table.Decoded(5) {
		t.Fatalf("unexpected state: loaded=%v dec1=%v dec2=%v dec5=%v",
			table.Loaded(), table.Decoded(1), table.Decoded(2), table.Decoded(5))
	}
	if got := table.DecodedCount(); got != 1 {
		t.Fatalf("DecodedCount() = %d, want 1 (shared slot)", got)
	}
	if got := decodeCalls.Load(); got != 1 {
		t.Fatalf("decodeCalls = %d, want 1", got)
	}
	if v, ok := table.Get(5); !ok || v != "beta" {
		t.Fatalf("Get(5) = (%q, %v), want (beta, true)", v, ok)
	}
	if got := table.DecodedCount(); got != 2 {
		t.Fatalf("DecodedCount() after Get(5) = %d, want 2", got)
	}
}

func TestLazyTagTableConcurrent(t *testing.T) {
	t.Parallel()

	payload := appendInlineString(nil, "shared")
	var index []byte
	index = appendUvarint(index, 2)
	index = appendInlineString(index, "en")
	index = appendUvarint(index, 0)
	index = appendUvarint(index, uint64(len(payload)))
	index = appendInlineString(index, "en-US")
	index = appendUvarint(index, 0)
	index = appendUvarint(index, uint64(len(payload)))

	var decodeCalls atomic.Int32
	table := NewLazyTagTable[string](
		string(index),
		func() string { return string(payload) },
		func() string { return "" },
		func(r *Reader, _ string) string {
			decodeCalls.Add(1)
			return r.InlineString()
		},
	)

	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			_ = table.Loaded()
			_ = table.Decoded("en")
			if v, ok := table.Get("en"); !ok || v != "shared" {
				t.Errorf("Get(en) = (%q, %v), want (shared, true)", v, ok)
			}
			if v, ok := table.Get("en-US"); !ok || v != "shared" {
				t.Errorf("Get(en-US) = (%q, %v), want (shared, true)", v, ok)
			}
			_ = table.Decoded("en-US")
		})
	}
	wg.Wait()

	if !table.Loaded() || !table.Decoded("en") || !table.Decoded("en-US") || table.Decoded("fr") {
		t.Fatalf("unexpected tag table state")
	}
	if got := decodeCalls.Load(); got != 1 {
		t.Fatalf("decodeCalls = %d, want 1", got)
	}
}

func TestIndexedMapsAndChunkedTables(t *testing.T) {
	t.Parallel()

	keys := []string{"EUR", "JPY", "USD"}
	var mapBlob []byte
	mapBlob = appendUvarint(mapBlob, 2)
	mapBlob = appendUvarint(mapBlob, 0) // EUR
	mapBlob = appendInlineString(mapBlob, "Euro")
	mapBlob = appendUvarint(mapBlob, 2) // USD (delta +2)
	mapBlob = appendInlineString(mapBlob, "US Dollar")

	r := NewReader(string(mapBlob))
	gotMap := IndexedStringMap(&r, keys)
	wantMap := map[string]string{"EUR": "Euro", "USD": "US Dollar"}
	if !maps.Equal(gotMap, wantMap) || !r.Done() {
		t.Fatalf("IndexedStringMap() = %v (done=%v), want %v", gotMap, r.Done(), wantMap)
	}

	chunks := []string{
		string(appendInlineString(nil, "chunk0-val")),
		string(appendInlineString(nil, "chunk1-val")),
	}
	var idx []byte
	idx = appendUvarint(idx, 2)
	// loc 1 -> chunk 0
	idx = appendUvarint(idx, 1)
	idx = appendUvarint(idx, 0)
	idx = appendUvarint(idx, 0)
	idx = appendUvarint(idx, uint64(len(chunks[0])))
	// loc 4 -> chunk 1
	idx = appendUvarint(idx, 3)
	idx = appendUvarint(idx, 1)
	idx = appendUvarint(idx, 0)
	idx = appendUvarint(idx, uint64(len(chunks[1])))

	tbl := NewLazyChunkedLocaleTable[uint16, string](
		string(idx),
		func(i int) string { return chunks[i] },
		func(r *Reader) string { return r.InlineString() },
	)
	if v, ok := tbl.Get(4); !ok || v != "chunk1-val" {
		t.Fatalf("chunked Get(4) = (%q, %v), want (chunk1-val, true)", v, ok)
	}
	if tbl.Decoded(1) || !tbl.Decoded(4) {
		t.Fatalf("unexpected decoded state: loc1=%v loc4=%v", tbl.Decoded(1), tbl.Decoded(4))
	}
}
