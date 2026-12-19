// Hand-written decode foundation; see doc.go for the trust contract.

package codec

import (
	"slices"
	"sync"
	"sync/atomic"
)

// Reader walks a generated blob string by byte index.
//
// It is a value type: copy it freely to snapshot a cursor. The advancing methods
// use a pointer receiver so the cursor moves in place inside a decode loop. The
// underlying data is an immutable const string, so copies share it safely with
// no aliasing hazard.
type Reader struct {
	data string
	pos  int
}

// NewReader returns a Reader positioned at the start of blob.
func NewReader(blob string) Reader {
	return Reader{data: blob}
}

// Done reports whether the cursor has reached the end of the blob. A decode loop
// driven by a leading record count does not need this, but it is the natural
// terminator for streams whose length is implied by the blob itself.
func (r *Reader) Done() bool {
	return r.pos >= len(r.data)
}

// Pos returns the current byte offset of the cursor.
func (r *Reader) Pos() int {
	return r.pos
}

// Uvarint reads one unsigned LEB128 varint and advances the cursor past it.
//
// Encoding: 7 bits per byte, little-endian, with the high bit set on every byte
// except the last. This is the same wire form as encoding/binary's Uvarint, but
// inlined over a string cursor to stay zero-allocation and to read straight from
// the const _data without a []byte view.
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

// Zigzag reads one zigzag-encoded signed LEB128 varint and advances the cursor
// past it. Zigzag maps signed values to unsigned so that small-magnitude
// negatives stay small on the wire: n is encoded as (n<<1)^(n>>63), and decoded
// here as (u>>1)^-(u&1). The timezone domain requires it: metazone period
// boundaries are int64 instants whose open ends are the int64 min/max sentinels,
// the first signed stream in the generated payload.
func (r *Reader) Zigzag() int64 {
	u := r.Uvarint()
	return int64(u>>1) ^ -int64(u&1)
}

// DeltaReader decodes a monotonically non-decreasing stream of uint64 values
// layered on Uvarint. The generator writes each value as its gap from the
// previous one (the first gap is measured from zero), so the on-wire numbers
// stay small for sorted keys. DeltaReader holds the running previous value; the
// caller holds nothing, which keeps the call site minimal.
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

// Next32 is Next for streams whose keys the generator packed into 32 bits. It
// returns the low 32 bits of the reconstructed value. Per the package trust
// contract the high bits are always zero for such a stream, so the mask is an
// exact, lossless narrowing that keeps the value in uint32 without a conversion
// the toolchain must treat as a possible overflow.
func (d *DeltaReader) Next32() uint32 {
	return uint32(d.Next() & 0xFFFFFFFF)
}

// StringRef reads a (uvarint offset, uvarint length) pair from the cursor and
// resolves it against data, returning a zero-copy substring. data is the caller's
// own domain-private _data table; codec never holds it.
//
// An offset or length past the end of data is a generator defect and trips Go's
// bounds check, which is the intended and only runtime assertion.
func (r *Reader) StringRef(data string) string {
	off := r.Uvarint()
	length := r.Uvarint()
	return data[off : off+length]
}

// StringRefSlice reads a count-prefixed sequence of string references from the
// cursor and resolves each reference against data.
func (r *Reader) StringRefSlice(data string) []string {
	count := r.Uvarint()
	out := make([]string, count)
	for i := range out {
		out[i] = r.StringRef(data)
	}
	return out
}

// StringRefMap reads a count-prefixed map whose keys and values are string
// references resolved against data. A zero count returns nil because generated
// optional map fields use nil as their absent value.
func (r *Reader) StringRefMap(data string) map[string]string {
	count := r.Uvarint()
	if count == 0 {
		return nil
	}
	out := make(map[string]string, count)
	for range count {
		key := r.StringRef(data)
		out[key] = r.StringRef(data)
	}
	return out
}

// StringRefKeyMap reads a count-prefixed map whose keys are string references
// resolved against data and whose values are decoded by decode.
func StringRefKeyMap[V any](r *Reader, data string, decode func(*Reader) V) map[string]V {
	count := r.Uvarint()
	if count == 0 {
		return nil
	}
	out := make(map[string]V, count)
	for range count {
		key := r.StringRef(data)
		out[key] = decode(r)
	}
	return out
}

// CountedSlice reads a count-prefixed sequence whose values are decoded by
// decode. A zero count returns an empty non-nil slice, matching Go's natural
// make([]T, 0) behavior for generated present-but-empty sequences.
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

// StringRefSlice decodes a whole generated blob that contains only a
// count-prefixed sequence of string references.
func StringRefSlice(blob, data string) []string {
	r := NewReader(blob)
	return r.StringRefSlice(data)
}

// LazyStrings decodes a StringRefSlice blob on first access and returns a
// defensive clone on each Get. It replaces the per-domain
// (sync.Once, []string, loader, clone-accessor) quadruple with one owner.
type LazyStrings struct {
	once  sync.Once
	blob  string
	data  string
	value []string
}

// NewLazyStrings returns a LazyStrings that decodes blob against the shared data
// pool the first time Get is called.
func NewLazyStrings(blob, data string) *LazyStrings {
	return &LazyStrings{blob: blob, data: data}
}

// Get returns a clone of the decoded strings, decoding once on first use.
func (l *LazyStrings) Get() []string {
	l.once.Do(func() { l.value = StringRefSlice(l.blob, l.data) })
	return slices.Clone(l.value)
}

// Byte reads a single byte and advances the cursor.
func (r *Reader) Byte() byte {
	b := r.data[r.pos]
	r.pos++
	return b
}

// InlineString reads a length-prefixed UTF-8 string stored directly in the
// cursor's blob without referencing a separate _data string table.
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

// LazyInlineStrings decodes an inline-string slice blob on first access without
// touching a domain's compressed _data pool.
type LazyInlineStrings struct {
	once  sync.Once
	blob  string
	value []string
}

// NewLazyInlineStrings returns a LazyInlineStrings for an inline-string blob.
func NewLazyInlineStrings(blob string) *LazyInlineStrings {
	return &LazyInlineStrings{blob: blob}
}

// Get returns a defensive clone of the decoded strings.
func (l *LazyInlineStrings) Get() []string {
	l.once.Do(func() {
		r := NewReader(l.blob)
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
	indexBlob   string
	getData     func() string
	getPool     func() string
	decode      func(r *Reader, pool string) T
	getChunk    func(int) string
	decodeChunk func(r *Reader) T
	slots       []*localeSlot[T]
}

// NewLazyLocaleTable constructs a per-locale lazy table backed by a single data
// blob and shared string pool.
func NewLazyLocaleTable[K ~uint16, T any](indexBlob string, getData, getPool func() string, decode func(r *Reader, pool string) T) *LazyLocaleTable[K, T] {
	return &LazyLocaleTable[K, T]{
		indexBlob: indexBlob,
		getData:   getData,
		getPool:   getPool,
		decode:    decode,
	}
}

// NewLazyChunkedLocaleTable constructs a per-locale lazy table backed by
// self-contained inline-string compressed chunks.
func NewLazyChunkedLocaleTable[K ~uint16, T any](indexBlob string, getChunk func(int) string, decode func(r *Reader) T) *LazyLocaleTable[K, T] {
	return &LazyLocaleTable[K, T]{
		indexBlob:   indexBlob,
		getChunk:    getChunk,
		decodeChunk: decode,
	}
}

func (t *LazyLocaleTable[K, T]) loadIndex() {
	defer t.indexLoaded.Store(true)
	r := NewReader(t.indexBlob)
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
		if t.getChunk != nil {
			data := t.getChunk(int(slot.chunk))
			r := NewReader(data[slot.off : slot.off+slot.len])
			slot.value = t.decodeChunk(&r)
		} else {
			data := t.getData()
			pool := t.getPool()
			r := NewReader(data[slot.off : slot.off+slot.len])
			slot.value = t.decode(&r, pool)
		}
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
	indexBlob   string
	getData     func() string
	getPool     func() string
	decode      func(r *Reader, pool string) T
	getChunk    func(int) string
	decodeChunk func(r *Reader) T
	slots       map[string]*localeSlot[T]
}

// NewLazyTagTable constructs a per-tag lazy table backed by a single data blob
// and shared string pool.
func NewLazyTagTable[T any](indexBlob string, getData, getPool func() string, decode func(r *Reader, pool string) T) *LazyTagTable[T] {
	return &LazyTagTable[T]{
		indexBlob: indexBlob,
		getData:   getData,
		getPool:   getPool,
		decode:    decode,
	}
}

// NewLazyChunkedTagTable constructs a per-tag lazy table backed by
// self-contained inline-string compressed chunks.
func NewLazyChunkedTagTable[T any](indexBlob string, getChunk func(int) string, decode func(r *Reader) T) *LazyTagTable[T] {
	return &LazyTagTable[T]{
		indexBlob:   indexBlob,
		getChunk:    getChunk,
		decodeChunk: decode,
	}
}

func (t *LazyTagTable[T]) loadIndex() {
	defer t.indexLoaded.Store(true)
	r := NewReader(t.indexBlob)
	count := r.Uvarint()
	slots := make(map[string]*localeSlot[T], count)
	type span struct {
		chunk    uint16
		off, len uint32
	}
	chunked := t.getChunk != nil
	shared := make(map[span]*localeSlot[T], count)
	for range count {
		tag := r.InlineString()
		var chunk uint16
		if chunked {
			chunk = uint16(r.Uvarint() & 0xFFFF)
		}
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
		if t.getChunk != nil {
			data := t.getChunk(int(slot.chunk))
			r := NewReader(data[slot.off : slot.off+slot.len])
			slot.value = t.decodeChunk(&r)
		} else {
			data := t.getData()
			pool := t.getPool()
			r := NewReader(data[slot.off : slot.off+slot.len])
			slot.value = t.decode(&r, pool)
		}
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
