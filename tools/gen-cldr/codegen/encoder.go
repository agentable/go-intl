package codegen

import (
	"fmt"
	"maps"
	"slices"
)

// blobEncoder accumulates a CLDR domain payload as raw bytes matching
// internal/cldr/codec.
type blobEncoder struct {
	buf  []byte
	prev uint64
}

func (e *blobEncoder) appendUvarint(x uint64) {
	for x >= 0x80 {
		e.buf = append(e.buf, byte(x)|0x80)
		x >>= 7
	}
	e.buf = append(e.buf, byte(x))
}

func (e *blobEncoder) appendDelta(v uint64) error {
	if v < e.prev {
		return fmt.Errorf("delta stream regressed: key %d follows %d", v, e.prev)
	}
	e.appendUvarint(v - e.prev)
	e.prev = v
	return nil
}

func (e *blobEncoder) appendZigzag(v int64) {
	e.appendUvarint(uint64((v << 1) ^ (v >> 63)))
}

func (e *blobEncoder) resetDelta() {
	e.prev = 0
}

func (e *blobEncoder) appendInlineString(s string) {
	e.appendUvarint(uint64(len(s)))
	e.buf = append(e.buf, s...)
}

func (e *blobEncoder) appendInlineStringSlice(values []string) {
	e.appendUvarint(uint64(len(values)))
	for _, value := range values {
		e.appendInlineString(value)
	}
}

func (e *blobEncoder) appendInlineStringMap(values map[string]string) {
	keys := slices.Sorted(maps.Keys(values))
	e.appendUvarint(uint64(len(keys)))
	for _, key := range keys {
		e.appendInlineString(key)
		e.appendInlineString(values[key])
	}
}

func appendInlineStringKeyMap[V any](e *blobEncoder, values map[string]V, encode func(V)) {
	keys := slices.Sorted(maps.Keys(values))
	e.appendUvarint(uint64(len(keys)))
	for _, key := range keys {
		e.appendInlineString(key)
		encode(values[key])
	}
}

func appendIndexedStringMap(e *blobEncoder, values map[string]string, keyIndex map[string]uint64) {
	appendIndexedKeyMap(e, values, keyIndex, func(value string) {
		e.appendInlineString(value)
	})
}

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

type blobSpan struct {
	start, length uint32
}

// appendDeduplicatedLocaleBlobs encodes one independent record per locale into
// a single uncompressed data blob (deduplicating byte-identical locales) and
// writes the sorted locale-delta index blob of (offset, length) spans.
func appendDeduplicatedLocaleBlobs(locales []string, localeIndex map[string]uint64, encodeOne func(e *blobEncoder, locale string)) (indexBytes, dataBytes []byte, err error) {
	var index, data blobEncoder
	seen := make(map[string]blobSpan, len(locales))
	err = index.appendLocaleDeltaRecords(locales, localeIndex, func(locale string) {
		var rec blobEncoder
		encodeOne(&rec, locale)
		raw := rec.bytes()
		if ref, ok := seen[string(raw)]; ok {
			index.appendUvarint(uint64(ref.start))
			index.appendUvarint(uint64(ref.length))
			return
		}
		ref := blobSpan{start: uint32(len(data.buf)), length: uint32(len(raw))}
		data.buf = append(data.buf, raw...)
		seen[string(raw)] = ref
		index.appendUvarint(uint64(ref.start))
		index.appendUvarint(uint64(ref.length))
	})
	if err != nil {
		return nil, nil, err
	}
	return index.bytes(), data.bytes(), nil
}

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

func appendUint32DeltaSlice[V any](e *blobEncoder, values []V, key func(V) (uint32, error), encode func(V)) error {
	return appendUint64DeltaSlice(e, values, func(value V) (uint64, error) {
		k, err := key(value)
		return uint64(k), err
	}, encode)
}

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
