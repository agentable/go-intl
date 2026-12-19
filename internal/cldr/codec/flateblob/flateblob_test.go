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
