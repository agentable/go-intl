package codec

import (
	"maps"
	"math"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
)

func appendUvarint(dst []byte, x uint64) []byte {
	for x >= 0x80 {
		dst = append(dst, byte(x)|0x80)
		x >>= 7
	}
	return append(dst, byte(x))
}

func appendDelta(dst []byte, values []uint64) []byte {
	var prev uint64
	for _, v := range values {
		dst = appendUvarint(dst, v-prev)
		prev = v
	}
	return dst
}

func appendZigzag(dst []byte, v int64) []byte {
	return appendUvarint(dst, uint64((v<<1)^(v>>63)))
}

func appendInlineString(dst []byte, s string) []byte {
	dst = appendUvarint(dst, uint64(len(s)))
	return append(dst, s...)
}

func TestUvarint(t *testing.T) {
	t.Parallel()
	for _, val := range []uint64{0, 1, 127, 128, 300, math.MaxUint32, math.MaxUint64} {
		blob := string(appendUvarint(nil, val))
		r := NewReader(blob)
		if got := r.Uvarint(); got != val {
			t.Errorf("Uvarint() = %d, want %d", got, val)
		}
		if !r.Done() {
			t.Errorf("Done() = false after reading %d", val)
		}
	}
}

func TestDelta(t *testing.T) {
	t.Parallel()
	values := []uint64{0, 1, 2, 130, 130, 100000, math.MaxUint32}
	r := NewReader(string(appendDelta(nil, values)))
	d := Delta(&r)
	for i, want := range values {
		if got := d.Next32(); uint64(got) != want {
			t.Fatalf("value %d: Next32() = %d, want %d", i, got, want)
		}
	}
	if !r.Done() {
		t.Error("Done() = false")
	}
}

func TestZigzag(t *testing.T) {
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
		t.Error("Done() = false")
	}
}

func TestInlineStringsAndMaps(t *testing.T) {
	t.Parallel()
	var buf []byte
	buf = appendUvarint(buf, 2)
	buf = appendInlineString(buf, "alpha")
	buf = appendInlineString(buf, "beta")
	r := NewReader(string(buf))
	if got := r.InlineStringSlice(); !slices.Equal(got, []string{"alpha", "beta"}) {
		t.Fatalf("InlineStringSlice() = %v", got)
	}

	buf = buf[:0]
	buf = appendUvarint(buf, 2)
	buf = appendInlineString(buf, "k1")
	buf = appendInlineString(buf, "v1")
	buf = appendInlineString(buf, "k2")
	buf = appendInlineString(buf, "v2")
	r = NewReader(string(buf))
	if got := r.InlineStringMap(); !maps.Equal(got, map[string]string{"k1": "v1", "k2": "v2"}) {
		t.Fatalf("InlineStringMap() = %v", got)
	}

	lazy := NewLazyInlineStrings(NewSpan(string(appendInlineString(appendInlineString(appendUvarint(nil, 2), "ab"), "cd"))))
	got := lazy.Get()
	if !slices.Equal(got, []string{"ab", "cd"}) {
		t.Fatalf("LazyInlineStrings.Get() = %v", got)
	}
	got[0] = "mutated"
	if lazy.Get()[0] != "ab" {
		t.Fatal("LazyInlineStrings.Get() did not clone")
	}
}

func TestLazySpanLocaleTableConcurrentAndEmpty(t *testing.T) {
	t.Parallel()

	empty := NewLazySpanLocaleTable[uint16, string](
		NewSpan(string(appendUvarint(nil, 0))),
		NewSpan(""),
		func(r *Reader) string { return r.InlineString() },
	)
	if empty.Loaded() {
		t.Fatal("empty table Loaded() = true before access")
	}
	if _, ok := empty.Get(0); ok {
		t.Fatal("empty table Get(0) = true, want false")
	}
	if !empty.Loaded() || empty.DecodedCount() != 0 {
		t.Fatal("unexpected empty table state")
	}

	payload := appendInlineString(nil, "alpha")
	betaOff := uint64(len(payload))
	payload = appendInlineString(payload, "beta")

	var index []byte
	index = appendUvarint(index, 3)
	index = appendUvarint(index, 1)
	index = appendUvarint(index, 0)
	index = appendUvarint(index, betaOff)
	index = appendUvarint(index, 1)
	index = appendUvarint(index, 0)
	index = appendUvarint(index, betaOff)
	index = appendUvarint(index, 3)
	index = appendUvarint(index, betaOff)
	index = appendUvarint(index, uint64(len(payload))-betaOff)

	var decodeCalls atomic.Int32
	table := NewLazySpanLocaleTable[uint16, string](
		NewSpan(string(index)),
		NewSpan(string(payload)),
		func(r *Reader) string {
			decodeCalls.Add(1)
			return r.InlineString()
		},
	)

	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if v, ok := table.Get(1); !ok || v != "alpha" {
				t.Errorf("Get(1) = (%q, %v)", v, ok)
			}
			if v, ok := table.Get(2); !ok || v != "alpha" {
				t.Errorf("Get(2) = (%q, %v)", v, ok)
			}
		})
	}
	wg.Wait()

	if decodeCalls.Load() != 1 || table.DecodedCount() != 1 {
		t.Fatalf("decodeCalls=%d DecodedCount=%d, want 1", decodeCalls.Load(), table.DecodedCount())
	}
	if v, ok := table.Get(5); !ok || v != "beta" {
		t.Fatalf("Get(5) = (%q, %v)", v, ok)
	}
}

func TestLazyChunkedTagTableConcurrent(t *testing.T) {
	t.Parallel()

	payload := appendInlineString(nil, "shared")
	var index []byte
	index = appendUvarint(index, 2)
	index = appendInlineString(index, "en")
	index = appendUvarint(index, 0)
	index = appendUvarint(index, 0)
	index = appendUvarint(index, uint64(len(payload)))
	index = appendInlineString(index, "en-US")
	index = appendUvarint(index, 0)
	index = appendUvarint(index, 0)
	index = appendUvarint(index, uint64(len(payload)))

	var calls atomic.Int32
	table := NewLazyChunkedTagTable[string](
		NewSpan(string(index)),
		func(int) string { return string(payload) },
		func(r *Reader) string {
			calls.Add(1)
			return r.InlineString()
		},
	)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if v, ok := table.Get("en"); !ok || v != "shared" {
				t.Errorf("Get(en) = (%q, %v)", v, ok)
			}
			if v, ok := table.Get("en-US"); !ok || v != "shared" {
				t.Errorf("Get(en-US) = (%q, %v)", v, ok)
			}
		})
	}
	wg.Wait()
	if calls.Load() != 1 {
		t.Fatalf("calls = %d, want 1", calls.Load())
	}
}
