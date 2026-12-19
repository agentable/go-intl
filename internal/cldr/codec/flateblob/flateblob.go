// Package flateblob provides lazy raw-flate decompression for embedded CLDR
// binary payloads. Keeping compress/flate in its own leaf package ensures
// domains with small uncompressed payloads (list, locale) do not link flate.
package flateblob

import (
	"compress/flate"
	"io"
	"strings"
	"sync"
	"sync/atomic"
)

// Blob lazily inflates a raw-flate-compressed payload slice on first Get.
type Blob struct {
	once       sync.Once
	compressed string
	rawLen     int
	value      string
	loaded     atomic.Bool
}

// New wraps a raw-flate-compressed slice with its known uncompressed length so
// inflation allocates a single exact-sized buffer.
func New(compressed string, rawLen int) *Blob {
	return &Blob{compressed: compressed, rawLen: rawLen}
}

// Loaded reports whether the flate payload has been inflated.
func (b *Blob) Loaded() bool {
	return b.loaded.Load()
}

// Get returns the uncompressed blob string, inflating once on first access.
func (b *Blob) Get() string {
	b.once.Do(func() {
		buf := make([]byte, b.rawLen)
		zr := flate.NewReader(strings.NewReader(b.compressed))
		if _, err := io.ReadFull(zr, buf); err != nil {
			panic("cldr/flateblob: corrupt embedded flate payload: " + err.Error())
		}
		_ = zr.Close()
		b.value = string(buf)
		b.loaded.Store(true)
	})
	return b.value
}

// Chunked lazily inflates individual raw-flate chunks from one packed payload.
// Wire format: [count uvarint] then count × [rawLen uvarint, compLen uvarint, bytes].
type Chunked struct {
	initOnce sync.Once
	loaded   atomic.Bool
	raw      string
	chunks   []Blob
}

// NewChunked wraps a packed sequence of raw-flate chunks without inflating any.
func NewChunked(raw string) *Chunked {
	return &Chunked{raw: raw}
}

// Loaded reports whether at least one chunk has been inflated.
func (c *Chunked) Loaded() bool {
	return c.loaded.Load()
}

// ChunkCount returns the number of chunks in the packed payload without inflating.
func (c *Chunked) ChunkCount() int {
	c.initOnce.Do(c.init)
	return len(c.chunks)
}

// ChunkLoaded reports whether chunk i has been inflated.
func (c *Chunked) ChunkLoaded(i int) bool {
	if !c.loaded.Load() {
		return false
	}
	return c.chunks[i].Loaded()
}

// Chunk returns the uncompressed bytes of chunk i, inflating only chunk i once.
func (c *Chunked) Chunk(i int) string {
	c.initOnce.Do(c.init)
	v := c.chunks[i].Get()
	c.loaded.Store(true)
	return v
}

func (c *Chunked) init() {
	pos := 0
	readUvarint := func() int {
		var x uint64
		var shift uint
		for {
			b := c.raw[pos]
			pos++
			x |= uint64(b&0x7f) << shift
			if b < 0x80 {
				return int(x) // #nosec G115 -- trusted generated length bounded by payload.
			}
			shift += 7
		}
	}
	count := readUvarint()
	chunks := make([]Blob, count)
	for i := range count {
		rawLen := readUvarint()
		compLen := readUvarint()
		chunks[i] = Blob{
			compressed: c.raw[pos : pos+compLen],
			rawLen:     rawLen,
		}
		pos += compLen
	}
	c.chunks = chunks
}
