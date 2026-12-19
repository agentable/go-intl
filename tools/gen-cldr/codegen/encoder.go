package codegen

import (
	"fmt"
	"maps"
	"slices"
)

// blobEncoder accumulates a CLDR domain payload as raw bytes using the same wire
// contract read by internal/cldr/codec. The encoder and decoder ship together;
// the round-trip gate in tools/gen-cldr proves they stay in sync.
//
// Each primitive here has a decode counterpart:
//
//   - appendUvarint  <-> codec.Reader.Uvarint
//   - appendDelta    <-> codec.DeltaReader.Next
//   - appendStringRef <-> codec.Reader.StringRef
//   - appendStringRefSlice <-> codec.Reader.StringRefSlice
//   - appendStringRefMap   <-> codec.Reader.StringRefMap
//   - appendStringRefKeyMap <-> codec.StringRefKeyMap
//   - appendCountedSlice <-> codec.CountedSlice
//   - appendLocaleDeltaRecords <-> codec.Uint16DeltaMap
//   - appendUint32DeltaSlice <-> codec.Uint32DeltaSlice
//   - appendZigzag   <-> codec.Reader.Zigzag
//
// A new primitive is added only when a domain blob requires it, never
// speculatively.
type blobEncoder struct {
	buf  []byte
	prev uint64 // running previous value for the delta stream
}

// appendUvarint writes one unsigned LEB128 varint, the same wire form
// codec.Reader.Uvarint reads.
func (e *blobEncoder) appendUvarint(x uint64) {
	for x >= 0x80 {
		e.buf = append(e.buf, byte(x)|0x80)
		x >>= 7
	}
	e.buf = append(e.buf, byte(x))
}

// appendDelta writes the gap from the previous delta value (the first gap is
// measured from zero), reconstructed by codec.DeltaReader.Next. Values must be
// supplied in non-decreasing order; a regressing value would wrap the unsigned
// gap into garbage that decodes self-consistently but mis-keys every later
// record (and silently breaks binary-searched blobs), so fail loudly at
// generation time instead.
func (e *blobEncoder) appendDelta(v uint64) error {
	if v < e.prev {
		return fmt.Errorf("delta stream regressed: key %d follows %d", v, e.prev)
	}
	e.appendUvarint(v - e.prev)
	e.prev = v
	return nil
}

// appendZigzag writes one zigzag-encoded signed LEB128 varint, the wire form
// codec.Reader.Zigzag reads. It maps a signed value to unsigned as
// (v<<1)^(v>>63) so small-magnitude negatives stay compact.
func (e *blobEncoder) appendZigzag(v int64) {
	e.appendUvarint(uint64((v << 1) ^ (v >> 63)))
}

// resetDelta clears the running delta baseline so an encoder can carry several
// independent delta streams in sequence.
func (e *blobEncoder) resetDelta() {
	e.prev = 0
}

// appendStringRef writes a (offset, length) pair into the domain _data table,
// resolved by codec.Reader.StringRef against the same table.
func (e *blobEncoder) appendStringRef(ref StringRef) {
	e.appendUvarint(uint64(ref.start))
	e.appendUvarint(uint64(ref.length))
}

// appendStringRefSlice writes a count-prefixed sequence of string references.
func (e *blobEncoder) appendStringRefSlice(values []string, table *StringTable) {
	e.appendUvarint(uint64(len(values)))
	for _, value := range values {
		e.appendStringRef(table.Add(value))
	}
}

// appendStringRefMap writes a count-prefixed, key-sorted string-ref map.
func (e *blobEncoder) appendStringRefMap(values map[string]string, table *StringTable) {
	appendStringRefKeyMap(e, values, table, func(value string) {
		e.appendStringRef(table.Add(value))
	})
}

// appendInlineString writes a length-prefixed UTF-8 string directly into the blob.
func (e *blobEncoder) appendInlineString(s string) {
	e.appendUvarint(uint64(len(s)))
	e.buf = append(e.buf, s...)
}

// appendInlineStringSlice writes a count-prefixed sequence of inline strings.
func (e *blobEncoder) appendInlineStringSlice(values []string) {
	e.appendUvarint(uint64(len(values)))
	for _, value := range values {
		e.appendInlineString(value)
	}
}

// appendInlineStringMap writes a count-prefixed, key-sorted map of inline strings.
func (e *blobEncoder) appendInlineStringMap(values map[string]string) {
	keys := slices.Sorted(maps.Keys(values))
	e.appendUvarint(uint64(len(keys)))
	for _, key := range keys {
		e.appendInlineString(key)
		e.appendInlineString(values[key])
	}
}

// appendInlineStringKeyMap writes a count-prefixed, key-sorted map with inline
// keys and caller-encoded values.
func appendInlineStringKeyMap[V any](e *blobEncoder, values map[string]V, encode func(V)) {
	keys := slices.Sorted(maps.Keys(values))
	e.appendUvarint(uint64(len(keys)))
	for _, key := range keys {
		e.appendInlineString(key)
		encode(values[key])
	}
}

// appendIndexedStringMap writes a count-prefixed map whose sorted keys are
// delta-coded indices into keyIndex and whose values are inline strings.
func appendIndexedStringMap(e *blobEncoder, values map[string]string, keyIndex map[string]uint64) {
	appendIndexedKeyMap(e, values, keyIndex, func(value string) {
		e.appendInlineString(value)
	})
}

// appendIndexedKeyMap writes a count-prefixed map whose sorted keys are
// delta-coded indices into keyIndex and whose values are written by encode.
func appendIndexedKeyMap[V any](e *blobEncoder, values map[string]V, keyIndex map[string]uint64, encode func(V)) {
	keys := slices.Sorted(maps.Keys(values))
	e.appendUvarint(uint64(len(keys)))
	var prev uint64
	for _, key := range keys {
		idx := keyIndex[key]
		e.appendUvarint(idx - prev)
		prev = idx
		encode(values[key])
	}
}

func keyIndexMap(sortedKeys []string) map[string]uint64 {
	m := make(map[string]uint64, len(sortedKeys))
	for i, k := range sortedKeys {
		m[k] = uint64(i)
	}
	return m
}

// appendDeduplicatedLocaleBlobs encodes one independent record per locale into
// a shared data blob (deduplicating byte-identical locales) and writes the
// sorted locale-delta index blob of (offset, length) spans.
func appendDeduplicatedLocaleBlobs(locales []string, localeIndex map[string]uint64, encodeOne func(e *blobEncoder, locale string)) (indexBytes, dataBytes []byte, err error) {
	var index, data blobEncoder
	seen := make(map[string]StringRef, len(locales))
	err = index.appendLocaleDeltaRecords(locales, localeIndex, func(locale string) {
		var rec blobEncoder
		encodeOne(&rec, locale)
		raw := rec.bytes()
		if ref, ok := seen[string(raw)]; ok {
			index.appendStringRef(ref)
			return
		}
		ref := StringRef{start: uint32(len(data.buf)), length: uint32(len(raw))}
		data.buf = append(data.buf, raw...)
		seen[string(raw)] = ref
		index.appendStringRef(ref)
	})
	if err != nil {
		return nil, nil, err
	}
	return index.bytes(), data.bytes(), nil
}

// appendDeduplicatedTagBlobs encodes one independent record per sorted tag into
// a shared data blob (deduplicating byte-identical tags) and writes an inline
// tag -> (offset, length) index blob.
func appendDeduplicatedTagBlobs(tags []string, encodeOne func(e *blobEncoder, tag string)) (indexBytes, dataBytes []byte) {
	var index, data blobEncoder
	seen := make(map[string]StringRef, len(tags))
	index.appendUvarint(uint64(len(tags)))
	for _, tag := range tags {
		var rec blobEncoder
		encodeOne(&rec, tag)
		raw := rec.bytes()
		index.appendInlineString(tag)
		if ref, ok := seen[string(raw)]; ok {
			index.appendStringRef(ref)
			continue
		}
		ref := StringRef{start: uint32(len(data.buf)), length: uint32(len(raw))}
		data.buf = append(data.buf, raw...)
		seen[string(raw)] = ref
		index.appendStringRef(ref)
	}
	return index.bytes(), data.bytes()
}

// chunkTargetRawSize keeps each uncompressed chunk near raw-flate's sliding
// window while packing multiple sibling locales together once keys are
// delta-indexed.
const chunkTargetRawSize = 48 * 1024

type chunkSpan struct {
	chunk uint16
	off   uint32
	len   uint32
}

type chunkBuilder struct {
	chunks [][]byte
	cur    []byte
	seen   map[string]chunkSpan
}

func newChunkBuilder(capHint int) *chunkBuilder {
	return &chunkBuilder{seen: make(map[string]chunkSpan, capHint)}
}

func (cb *chunkBuilder) add(raw []byte) chunkSpan {
	if sp, ok := cb.seen[string(raw)]; ok {
		return sp
	}
	if len(cb.cur) > 0 && len(cb.cur)+len(raw) > chunkTargetRawSize {
		cb.chunks = append(cb.chunks, cb.cur)
		cb.cur = nil
	}
	sp := chunkSpan{
		chunk: uint16(len(cb.chunks)),
		off:   uint32(len(cb.cur)),
		len:   uint32(len(raw)),
	}
	cb.cur = append(cb.cur, raw...)
	cb.seen[string(raw)] = sp
	return sp
}

func (cb *chunkBuilder) pack() ([]byte, error) {
	if len(cb.cur) > 0 {
		cb.chunks = append(cb.chunks, cb.cur)
		cb.cur = nil
	}
	var out blobEncoder
	out.appendUvarint(uint64(len(cb.chunks)))
	for _, chunk := range cb.chunks {
		comp, err := compressFlate(chunk)
		if err != nil {
			return nil, err
		}
		out.appendUvarint(uint64(len(chunk)))
		out.appendUvarint(uint64(len(comp)))
		out.buf = append(out.buf, comp...)
	}
	return out.bytes(), nil
}

func appendChunkedLocaleBlobs(locales []string, localeIndex map[string]uint64, encodeOne func(e *blobEncoder, locale string)) (indexBytes, chunksBytes []byte, err error) {
	var index blobEncoder
	cb := newChunkBuilder(len(locales))
	err = index.appendLocaleDeltaRecords(locales, localeIndex, func(locale string) {
		var rec blobEncoder
		encodeOne(&rec, locale)
		sp := cb.add(rec.bytes())
		index.appendUvarint(uint64(sp.chunk))
		index.appendUvarint(uint64(sp.off))
		index.appendUvarint(uint64(sp.len))
	})
	if err != nil {
		return nil, nil, err
	}
	chunksBytes, err = cb.pack()
	if err != nil {
		return nil, nil, err
	}
	return index.bytes(), chunksBytes, nil
}

func appendChunkedTagBlobs(tags []string, encodeOne func(e *blobEncoder, tag string)) (indexBytes, chunksBytes []byte, err error) {
	var index blobEncoder
	cb := newChunkBuilder(len(tags))
	index.appendUvarint(uint64(len(tags)))
	for _, tag := range tags {
		var rec blobEncoder
		encodeOne(&rec, tag)
		sp := cb.add(rec.bytes())
		index.appendInlineString(tag)
		index.appendUvarint(uint64(sp.chunk))
		index.appendUvarint(uint64(sp.off))
		index.appendUvarint(uint64(sp.len))
	}
	chunksBytes, err = cb.pack()
	if err != nil {
		return nil, nil, err
	}
	return index.bytes(), chunksBytes, nil
}

// appendStringRefKeyMap writes a count-prefixed, key-sorted map whose keys are
// string references and whose values are written by encode.
func appendStringRefKeyMap[V any](e *blobEncoder, values map[string]V, table *StringTable, encode func(V)) {
	keys := slices.Sorted(maps.Keys(values))
	e.appendUvarint(uint64(len(keys)))
	for _, key := range keys {
		e.appendStringRef(table.Add(key))
		encode(values[key])
	}
}

// appendCountedSlice writes a count-prefixed sequence whose values are written by
// encode.
func appendCountedSlice[V any](e *blobEncoder, values []V, encode func(V)) {
	e.appendUvarint(uint64(len(values)))
	for _, value := range values {
		encode(value)
	}
}

type localeDeltaRecord struct {
	locale string
	index  uint64
}

type uintDeltaRecord[V any] struct {
	value V
	key   uint64
}

// appendLocaleDeltaRecords writes a count-prefixed locale-index delta stream.
// Callers provide the domain-owned locale set; this primitive owns kernel-index
// lookup and appendUint64DeltaSlice owns ordering.
func (e *blobEncoder) appendLocaleDeltaRecords(locales []string, localeIndex map[string]uint64, encode func(locale string)) error {
	records := make([]localeDeltaRecord, len(locales))
	for i, locale := range locales {
		idx, err := localeIndexValue(localeIndex, locale)
		if err != nil {
			return err
		}
		records[i] = localeDeltaRecord{locale: locale, index: idx}
	}
	return appendUint64DeltaSlice(e, records, func(record localeDeltaRecord) (uint64, error) {
		return record.index, nil
	}, func(record localeDeltaRecord) {
		encode(record.locale)
	})
}

// appendUint32DeltaSlice writes a count-prefixed sequence whose uint32 keys are
// sorted, delta-coded in ascending order, and whose values are written by encode.
func appendUint32DeltaSlice[V any](e *blobEncoder, values []V, key func(V) (uint32, error), encode func(V)) error {
	return appendUint64DeltaSlice(e, values, func(value V) (uint64, error) {
		k, err := key(value)
		return uint64(k), err
	}, encode)
}

// appendUint64DeltaSlice writes a count-prefixed sequence whose uint64 keys are
// sorted, delta-coded in ascending order, and whose values are written by encode.
func appendUint64DeltaSlice[V any](e *blobEncoder, values []V, key func(V) (uint64, error), encode func(V)) error {
	records := make([]uintDeltaRecord[V], len(values))
	for i, value := range values {
		k, err := key(value)
		if err != nil {
			return err
		}
		records[i] = uintDeltaRecord[V]{value: value, key: k}
	}
	slices.SortStableFunc(records, func(a, b uintDeltaRecord[V]) int {
		return cmpUint64(a.key, b.key)
	})

	e.resetDelta()
	e.appendUvarint(uint64(len(records)))
	for _, record := range records {
		if err := e.appendDelta(record.key); err != nil {
			return err
		}
		encode(record.value)
	}
	return nil
}

// bytes returns the accumulated blob.
func (e *blobEncoder) bytes() []byte {
	return e.buf
}

func localeIndexValue(idx map[string]uint64, locale string) (uint64, error) {
	i, ok := idx[locale]
	if !ok {
		return 0, fmt.Errorf("locale %q missing from kernel locale registry", locale)
	}
	return i, nil
}

func cmpUint64(a, b uint64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}
