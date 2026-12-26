package codegen

import (
	"bytes"
	"strings"
	"testing"
)

func TestRenderPayloadFilesEmitsZeroInitEmbedAndBlobs(t *testing.T) {
	t.Parallel()

	binaryBlob := []byte{0, 'A', '\n', '"'}

	got, err := renderPayloadFiles("number",
		payloadBlob{name: "_symbolsBlob", bytes: binaryBlob},
		payloadBlob{name: "_patternsBlob", bytes: []byte("pattern"), flate: true},
		payloadBlob{name: "_chunksBlob", bytes: []byte("chunks"), chunked: true},
	)
	if err != nil {
		t.Fatalf("renderPayloadFiles() error = %v", err)
	}
	src := string(got.goSrc)
	assertSourceContainsAll(t, "renderPayloadFiles() output", src,
		generatedHeader,
		"package number",
		"//go:embed data.bin",
		"var _payload string",
		"_symbolsBlob  = codec.Span{Data: &_payload,",
		"_patternsBlob = flateblob.Blob{Data: &_payload,",
		"_chunksBlob   = flateblob.Chunked{Data: &_payload,",
	)
	if strings.Contains(src, "_payload[") {
		t.Fatalf("renderPayloadFiles() emitted runtime slice expression:\n%s", src)
	}
	if !bytes.HasPrefix(got.bin, []byte(binaryPayloadMagic)) {
		t.Fatalf("data.bin missing magic %q", binaryPayloadMagic)
	}
}

func TestRenderPayloadFilesReturnsFormatError(t *testing.T) {
	t.Parallel()

	if _, err := renderPayloadFiles("not-valid-package", payloadBlob{name: "_x", bytes: []byte("a")}); err == nil {
		t.Fatal("renderPayloadFiles() succeeded, want error")
	}
}
