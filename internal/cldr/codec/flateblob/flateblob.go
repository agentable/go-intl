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
