package flateblob

import (
	"bytes"
	"compress/flate"
	"sync"
	"testing"
)

func TestBlobInflatesOnceConcurrently(t *testing.T) {
	t.Parallel()

	const want = "hello flateblob payload hello flateblob payload 0123456789"
	var buf bytes.Buffer
	zw, err := flate.NewWriter(&buf, flate.BestCompression)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := zw.Write([]byte(want)); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	b := New(buf.String(), len(want))
	if b.Loaded() {
		t.Fatal("Loaded() = true before first Get()")
	}

	var wg sync.WaitGroup
	for range 16 {
		wg.Go(func() {
			if got := b.Get(); got != want {
				t.Errorf("Get() = %q, want %q", got, want)
			}
		})
	}
	wg.Wait()

	if !b.Loaded() {
		t.Fatal("Loaded() = false after Get()")
	}
}

func appendTestUvarint(dst []byte, x uint64) []byte {
	for x >= 0x80 {
		dst = append(dst, byte(x)|0x80)
		x >>= 7
	}
	return append(dst, byte(x))
}

func TestChunkedInflatesOnlyRequestedChunk(t *testing.T) {
	t.Parallel()

	inputs := []string{"chunk-zero-payload", "chunk-one-payload", "chunk-two-payload"}
	var packed []byte
	packed = appendTestUvarint(packed, uint64(len(inputs)))
	for _, s := range inputs {
		var comp bytes.Buffer
		zw, err := flate.NewWriter(&comp, flate.BestCompression)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := zw.Write([]byte(s)); err != nil {
			t.Fatal(err)
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
		packed = appendTestUvarint(packed, uint64(len(s)))
		packed = appendTestUvarint(packed, uint64(comp.Len()))
		packed = append(packed, comp.Bytes()...)
	}

	c := NewChunked(string(packed))
	if c.Loaded() || c.ChunkLoaded(0) || c.ChunkLoaded(1) {
		t.Fatal("chunked blob reported loaded before any Chunk() call")
	}
	if got := c.ChunkCount(); got != 3 {
		t.Fatalf("ChunkCount() = %d, want 3", got)
	}
	if c.Loaded() {
		t.Fatal("ChunkCount() should not inflate any chunk")
	}

	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if got := c.Chunk(1); got != inputs[1] {
				t.Errorf("Chunk(1) = %q, want %q", got, inputs[1])
			}
		})
	}
	wg.Wait()

	if !c.Loaded() || !c.ChunkLoaded(1) || c.ChunkLoaded(0) || c.ChunkLoaded(2) {
		t.Fatalf("unexpected chunk loaded state: loaded=%v c0=%v c1=%v c2=%v",
			c.Loaded(), c.ChunkLoaded(0), c.ChunkLoaded(1), c.ChunkLoaded(2))
	}
}
