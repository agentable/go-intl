// Hand-written decode foundation; see doc.go for the trust contract.

package codec

import (
	"slices"
	"sync"
	"sync/atomic"
)

// Span references a slice of an embedded payload string without generating
// package init() code. Populate Data, Start, and End in a package-level var
// literal so the linker resolves &_payload statically.
type Span struct {
	Data  *string
	Start int
	End   int
}

// NewSpan wraps a string as a Span for tests and non-embedded callers.
func NewSpan(s string) Span {
	return Span{Data: &s, Start: 0, End: len(s)}
}

// Get returns the substring referenced by this Span.
func (s Span) Get() string {
	if s.Data == nil {
		return ""
	}
	return (*s.Data)[s.Start:s.End]
}

// Reader walks a generated blob string by byte index.
//
// It is a value type: copy it freely to snapshot a cursor. The advancing methods
// use a pointer receiver so the cursor moves in place inside a decode loop.
type Reader struct {
	data string
	pos  int
}

// NewReader returns a Reader positioned at the start of blob.
func NewReader(blob string) Reader {
	return Reader{data: blob}
}

// Done reports whether the cursor has reached the end of the blob.
func (r *Reader) Done() bool {
	return r.pos >= len(r.data)
}

// Pos returns the current byte offset of the cursor.
func (r *Reader) Pos() int {
	return r.pos
}

// Byte reads a single byte and advances the cursor.
func (r *Reader) Byte() byte {
	b := r.data[r.pos]
	r.pos++
	return b
}

// Uvarint reads one unsigned LEB128 varint and advances the cursor past it.
func (r *Reader) Uvarint() uint64 {
	var x uint64
	var shift uint
	for {
		b := r.data[r.pos]
		r.pos++
		x |= uint64(b&0x7f) << shift
		if b < 0x80 {
			return x
		}
		shift += 7
	}
}

// Zigzag reads one zigzag-encoded signed LEB128 varint and advances the cursor.
func (r *Reader) Zigzag() int64 {
	u := r.Uvarint()
	return int64(u>>1) ^ -int64(u&1)
}

// DeltaReader decodes a monotonically non-decreasing stream of uint64 values
// layered on Uvarint.
type DeltaReader struct {
	r    *Reader
	prev uint64
}

// Delta returns a DeltaReader that reads its gaps from r.
func Delta(r *Reader) DeltaReader {
	return DeltaReader{r: r}
}

// Next reads the next gap and returns the reconstructed absolute value.
func (d *DeltaReader) Next() uint64 {
	d.prev += d.r.Uvarint()
	return d.prev
}

// Next32 is Next for streams whose keys are packed into 32 bits.
func (d *DeltaReader) Next32() uint32 {
	return uint32(d.Next() & 0xFFFFFFFF)
}

// InlineString reads a length-prefixed UTF-8 string stored directly in the
// cursor's blob.
func (r *Reader) InlineString() string {
	length := int(r.Uvarint()) // #nosec G115 -- trusted generated length bounded by blob size.
	start := r.pos
	r.pos += length
	return r.data[start:r.pos]
}

// InlineStringSlice reads a count-prefixed sequence of inline strings.
func (r *Reader) InlineStringSlice() []string {
	count := r.Uvarint()
	out := make([]string, count)
	for i := range out {
		out[i] = r.InlineString()
	}
	return out
}

// InlineStringMap reads a count-prefixed map of inline key and value strings.
func (r *Reader) InlineStringMap() map[string]string {
	count := r.Uvarint()
	if count == 0 {
		return nil
	}
	out := make(map[string]string, count)
	for range count {
		key := r.InlineString()
		out[key] = r.InlineString()
	}
	return out
}

// InlineStringKeyMap reads a count-prefixed map whose keys are inline strings
// and whose values are decoded by decode.
func InlineStringKeyMap[V any](r *Reader, decode func(*Reader) V) map[string]V {
	count := r.Uvarint()
	if count == 0 {
		return nil
	}
	out := make(map[string]V, count)
	for range count {
		key := r.InlineString()
		out[key] = decode(r)
	}
	return out
}

// IndexedStringMap reads a count-prefixed map whose keys are delta-coded
// indices into keys and whose values are inline strings.
func IndexedStringMap(r *Reader, keys []string) map[string]string {
	count := r.Uvarint()
	if count == 0 {
		return nil
	}
	out := make(map[string]string, count)
	d := Delta(r)
	for range count {
		out[keys[d.Next()]] = r.InlineString()
	}
	return out
}

// IndexedKeyMap reads a count-prefixed map whose keys are delta-coded indices
// into keys and whose values are decoded by decode.
func IndexedKeyMap[V any](r *Reader, keys []string, decode func(*Reader) V) map[string]V {
	count := r.Uvarint()
	if count == 0 {
		return nil
	}
	out := make(map[string]V, count)
	d := Delta(r)
	for range count {
		out[keys[d.Next()]] = decode(r)
	}
	return out
}

// CountedSlice reads a count-prefixed sequence whose values are decoded by decode.
func CountedSlice[V any](r *Reader, decode func(*Reader) V) []V {
	count := r.Uvarint()
	out := make([]V, count)
	for i := range out {
		out[i] = decode(r)
	}
	return out
}

// Uint16DeltaMap reads a count-prefixed map whose uint16 keys are delta-coded in
// ascending order and whose values are decoded by decode.
func Uint16DeltaMap[K ~uint16, V any](r *Reader, decode func(*Reader) V) map[K]V {
	count := r.Uvarint()
	out := make(map[K]V, count)
	keys := Delta(r)
	for range count {
		key := K(keys.Next())
		out[key] = decode(r)
	}
	return out
}

// Uint32DeltaSlice reads a count-prefixed sequence whose uint32 keys are
// delta-coded in ascending order and whose values are decoded by decode.
func Uint32DeltaSlice[V any](r *Reader, decode func(uint32, *Reader) V) []V {
	count := r.Uvarint()
	out := make([]V, count)
	keys := Delta(r)
	for i := range out {
		out[i] = decode(keys.Next32(), r)
	}
	return out
}

// LazyInlineStrings decodes an inline-string slice span on first access.
type LazyInlineStrings struct {
	Span  Span
	once  sync.Once
	value []string
}

// NewLazyInlineStrings returns a LazyInlineStrings for an inline-string span.
func NewLazyInlineStrings(span Span) *LazyInlineStrings {
	return &LazyInlineStrings{Span: span}
}

// Get returns a defensive clone of the decoded strings.
func (l *LazyInlineStrings) Get() []string {
	l.once.Do(func() {
		r := NewReader(l.Span.Get())
		l.value = r.InlineStringSlice()
	})
	return slices.Clone(l.value)
}

type localeSlot[T any] struct {
	once   sync.Once
	off    uint32
	len    uint32
	chunk  uint16
	loaded atomic.Bool
	value  T
}

// LazyLocaleTable indexes per-locale payload spans in a dense slice keyed by
// uint16 locale ID, decoding each locale at most once on first Get. Locales
// sharing the exact same span share one slot and decode only once.
type LazyLocaleTable[K ~uint16, T any] struct {
	indexOnce   sync.Once
	indexLoaded atomic.Bool
	indexSpan   Span
	dataSpan    Span
	getChunk    func(int) string
	decode      func(r *Reader) T
	slots       []*localeSlot[T]
}

// NewLazySpanLocaleTable constructs a per-locale lazy table backed by a single
// uncompressed inline-string payload span (for small domains without flate).
func NewLazySpanLocaleTable[K ~uint16, T any](indexSpan, dataSpan Span, decode func(r *Reader) T) *LazyLocaleTable[K, T] {
	return &LazyLocaleTable[K, T]{
		indexSpan: indexSpan,
		dataSpan:  dataSpan,
		decode:    decode,
	}
}

// NewLazyChunkedLocaleTable constructs a per-locale lazy table backed by
// self-contained inline-string compressed chunks.
func NewLazyChunkedLocaleTable[K ~uint16, T any](indexSpan Span, getChunk func(int) string, decode func(r *Reader) T) *LazyLocaleTable[K, T] {
	return &LazyLocaleTable[K, T]{
		indexSpan: indexSpan,
		getChunk:  getChunk,
		decode:    decode,
	}
}

func (t *LazyLocaleTable[K, T]) loadIndex() {
	defer t.indexLoaded.Store(true)
	r := NewReader(t.indexSpan.Get())
	count := r.Uvarint()
	if count == 0 {
		return
	}
	type entry struct {
		loc   uint16
		chunk uint16
		off   uint32
		len   uint32
	}
	chunked := t.getChunk != nil
	entries := make([]entry, count)
	keys := Delta(&r)
	var maxLoc uint16
	for i := range count {
		loc := uint16(keys.Next() & 0xFFFF)
		var chunk uint16
		if chunked {
			chunk = uint16(r.Uvarint() & 0xFFFF)
		}
		off := uint32(r.Uvarint() & 0xFFFFFFFF)
		length := uint32(r.Uvarint() & 0xFFFFFFFF)
		entries[i] = entry{loc: loc, chunk: chunk, off: off, len: length}
		if loc > maxLoc {
			maxLoc = loc
		}
	}
	slots := make([]*localeSlot[T], int(maxLoc)+1)
	type span struct {
		chunk    uint16
		off, len uint32
	}
	shared := make(map[span]*localeSlot[T], count)
	for _, e := range entries {
		sp := span{chunk: e.chunk, off: e.off, len: e.len}
		slot := shared[sp]
		if slot == nil {
			slot = &localeSlot[T]{chunk: e.chunk, off: e.off, len: e.len}
			shared[sp] = slot
		}
		slots[e.loc] = slot
	}
	t.slots = slots
}

// Get returns the decoded record for loc, decoding only loc on first access.
func (t *LazyLocaleTable[K, T]) Get(loc K) (T, bool) {
	t.indexOnce.Do(t.loadIndex)
	idx := int(loc)
	if idx >= len(t.slots) {
		var zero T
		return zero, false
	}
	slot := t.slots[idx]
	if slot == nil {
		var zero T
		return zero, false
	}
	slot.once.Do(func() {
		var data string
		if t.getChunk != nil {
			data = t.getChunk(int(slot.chunk))
		} else {
			data = t.dataSpan.Get()
		}
		r := NewReader(data[slot.off : slot.off+slot.len])
		slot.value = t.decode(&r)
		slot.loaded.Store(true)
	})
	return slot.value, true
}

// Loaded reports whether the locale index has been parsed.
func (t *LazyLocaleTable[K, T]) Loaded() bool {
	return t.indexLoaded.Load()
}

// Decoded reports whether loc's record has been decoded.
func (t *LazyLocaleTable[K, T]) Decoded(loc K) bool {
	if !t.indexLoaded.Load() {
		return false
	}
	idx := int(loc)
	if idx >= len(t.slots) || t.slots[idx] == nil {
		return false
	}
	return t.slots[idx].loaded.Load()
}

// DecodedCount returns the number of unique locale payload slots decoded so far.
func (t *LazyLocaleTable[K, T]) DecodedCount() int {
	if !t.indexLoaded.Load() {
		return 0
	}
	seen := make(map[*localeSlot[T]]struct{})
	for _, slot := range t.slots {
		if slot != nil && slot.loaded.Load() {
			seen[slot] = struct{}{}
		}
	}
	return len(seen)
}

// Keys returns all locale handles present in the index in ascending order.
func (t *LazyLocaleTable[K, T]) Keys() []K {
	t.indexOnce.Do(t.loadIndex)
	out := make([]K, 0, len(t.slots))
	for i, slot := range t.slots {
		if slot != nil {
			out = append(out, K(i))
		}
	}
	return out
}

// LazyTagTable indexes per-locale-tag payload spans and decodes each tag at
// most once on first Get. Tags sharing the same span share one slot.
type LazyTagTable[T any] struct {
	indexOnce   sync.Once
	indexLoaded atomic.Bool
	indexSpan   Span
	getChunk    func(int) string
	decode      func(r *Reader) T
	slots       map[string]*localeSlot[T]
}

// NewLazyChunkedTagTable constructs a per-tag lazy table backed by
// self-contained inline-string compressed chunks.
func NewLazyChunkedTagTable[T any](indexSpan Span, getChunk func(int) string, decode func(r *Reader) T) *LazyTagTable[T] {
	return &LazyTagTable[T]{
		indexSpan: indexSpan,
		getChunk:  getChunk,
		decode:    decode,
	}
}

func (t *LazyTagTable[T]) loadIndex() {
	defer t.indexLoaded.Store(true)
	r := NewReader(t.indexSpan.Get())
	count := r.Uvarint()
	slots := make(map[string]*localeSlot[T], count)
	type span struct {
		chunk    uint16
		off, len uint32
	}
	shared := make(map[span]*localeSlot[T], count)
	for range count {
		tag := r.InlineString()
		chunk := uint16(r.Uvarint() & 0xFFFF)
		off := uint32(r.Uvarint() & 0xFFFFFFFF)
		length := uint32(r.Uvarint() & 0xFFFFFFFF)
		sp := span{chunk: chunk, off: off, len: length}
		slot := shared[sp]
		if slot == nil {
			slot = &localeSlot[T]{chunk: chunk, off: off, len: length}
			shared[sp] = slot
		}
		slots[tag] = slot
	}
	t.slots = slots
}

// Get returns the decoded record for tag, decoding only tag on first access.
func (t *LazyTagTable[T]) Get(tag string) (T, bool) {
	t.indexOnce.Do(t.loadIndex)
	slot := t.slots[tag]
	if slot == nil {
		var zero T
		return zero, false
	}
	slot.once.Do(func() {
		data := t.getChunk(int(slot.chunk))
		r := NewReader(data[slot.off : slot.off+slot.len])
		slot.value = t.decode(&r)
		slot.loaded.Store(true)
	})
	return slot.value, true
}

// Loaded reports whether the tag index has been parsed.
func (t *LazyTagTable[T]) Loaded() bool {
	return t.indexLoaded.Load()
}

// Decoded reports whether tag's record has been decoded.
func (t *LazyTagTable[T]) Decoded(tag string) bool {
	if !t.indexLoaded.Load() {
		return false
	}
	slot := t.slots[tag]
	return slot != nil && slot.loaded.Load()
}
