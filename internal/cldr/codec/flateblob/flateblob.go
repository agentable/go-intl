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

// Blob lazily inflates a raw-flate-compressed payload span on first Get.
// Zero-init friendly: populate Data, Start, End, and RawLen in a package-level
// struct literal so the compiler emits a static relocation instead of an init().
type Blob struct {
	Data   *string
	Start  int
	End    int
	RawLen int
	once   sync.Once
	value  string
	loaded atomic.Bool
}

// New wraps a raw-flate-compressed string with its known uncompressed length.
func New(compressed string, rawLen int) *Blob {
	return &Blob{Data: &compressed, Start: 0, End: len(compressed), RawLen: rawLen}
}

// Loaded reports whether the flate payload has been inflated.
func (b *Blob) Loaded() bool {
	return b.loaded.Load()
}

// Get returns the uncompressed blob string, inflating once on first access.
func (b *Blob) Get() string {
	b.once.Do(func() {
		buf := make([]byte, b.RawLen)
		zr := flate.NewReader(strings.NewReader((*b.Data)[b.Start:b.End]))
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
	Data     *string
	Start    int
	End      int
	initOnce sync.Once
	loaded   atomic.Bool
	chunks   []Blob
}

// NewChunked wraps a packed sequence of raw-flate chunks without inflating any.
func NewChunked(raw string) *Chunked {
	return &Chunked{Data: &raw, Start: 0, End: len(raw)}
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
	raw := (*c.Data)[c.Start:c.End]
	pos := 0
	readUvarint := func() int {
		var x uint64
		var shift uint
		for {
			b := raw[pos]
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
			Data:   c.Data,
			Start:  c.Start + pos,
			End:    c.Start + pos + compLen,
			RawLen: rawLen,
		}
		pos += compLen
	}
	c.chunks = chunks
}
