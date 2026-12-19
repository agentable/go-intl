package codegen

import (
	"bytes"
	"strings"
	"testing"
)

func TestRenderPayloadFilesEmitsEmbedAndBlobs(t *testing.T) {
	t.Parallel()

	table := NewStringTable()
	table.Add("January")
	table.Add("February")
	binaryBlob := []byte{0, 'A', '\n', '"'}

	got, err := renderPayloadFiles("number", table, false,
		payloadBlob{name: "_symbolsBlob", bytes: binaryBlob},
		payloadBlob{name: "_patternsBlob", bytes: []byte("pattern"), flate: true},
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
		"_data",
		"_symbolsBlob",
		"_patternsBlob = flateblob.New(",
	)
	if !bytes.HasPrefix(got.bin, []byte(binaryPayloadMagic)) {
		t.Fatalf("data.bin missing magic %q", binaryPayloadMagic)
	}
	if !bytes.Contains(got.bin, []byte("JanuaryFebruary")) {
		t.Fatalf("data.bin missing raw string table")
	}

	dataIndex := strings.Index(src, "_data")
	symbolsIndex := strings.Index(src, "_symbolsBlob")
	patternsIndex := strings.Index(src, "_patternsBlob")
	if !(dataIndex >= 0 && dataIndex < symbolsIndex && symbolsIndex < patternsIndex) {
		t.Fatalf("renderPayloadFiles() var order = data:%d symbols:%d patterns:%d", dataIndex, symbolsIndex, patternsIndex)
	}
}

func TestRenderPayloadFilesReturnsFormatError(t *testing.T) {
	t.Parallel()

	if _, err := renderPayloadFiles("not-valid-package", NewStringTable(), false); err == nil {
		t.Fatal("renderPayloadFiles() succeeded, want error")
	}
}
