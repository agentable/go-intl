package codegen

import (
	"bytes"
	"compress/flate"
	"fmt"
)

const binaryPayloadMagic = "GICL"

type payloadBlob struct {
	name    string
	bytes   []byte
	flate   bool
	chunked bool
}

type payloadOutput struct {
	goSrc []byte
	bin   []byte
}

func compressFlate(raw []byte) ([]byte, error) {
	var out bytes.Buffer
	zw, err := flate.NewWriter(&out, flate.BestCompression)
	if err != nil {
		return nil, err
	}
	if _, err := zw.Write(raw); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// renderPayloadFiles emits a zero-init() data.go and binary data.bin.
// Every blob descriptor uses static struct literals with &_payload and integer
// bounds so the linker resolves all descriptors at link time with zero init().
func renderPayloadFiles(pkg string, blobs ...payloadBlob) (payloadOutput, error) {
	var bin bytes.Buffer
	bin.WriteString(binaryPayloadMagic)

	usesFlate := false
	usesSpan := false
	for _, blob := range blobs {
		if blob.flate || blob.chunked {
			usesFlate = true
		} else {
			usesSpan = true
		}
	}

	var b bytes.Buffer
	b.WriteString("package ")
	b.WriteString(pkg)
	b.WriteString("\n\nimport (\n\t_ \"embed\"\n")
	if usesSpan {
		b.WriteString("\n\t\"github.com/agentable/go-intl/internal/cldr/codec\"\n")
	}
	if usesFlate {
		b.WriteString("\n\t\"github.com/agentable/go-intl/internal/cldr/codec/flateblob\"\n")
	}
	b.WriteString(")\n\n//go:embed data.bin\nvar _payload string\n\nvar (\n")

	for _, blob := range blobs {
		start := bin.Len()
		switch {
		case blob.chunked:
			bin.Write(blob.bytes)
			end := bin.Len()
			fmt.Fprintf(&b, "\t%s = flateblob.Chunked{Data: &_payload, Start: %d, End: %d}\n", blob.name, start, end)
		case blob.flate:
			compressed, err := compressFlate(blob.bytes)
			if err != nil {
				return payloadOutput{}, fmt.Errorf("compress %s.%s: %w", pkg, blob.name, err)
			}
			bin.Write(compressed)
			end := bin.Len()
			fmt.Fprintf(&b, "\t%s = flateblob.Blob{Data: &_payload, Start: %d, End: %d, RawLen: %d}\n", blob.name, start, end, len(blob.bytes))
		default:
			bin.Write(blob.bytes)
			end := bin.Len()
			fmt.Fprintf(&b, "\t%s = codec.Span{Data: &_payload, Start: %d, End: %d}\n", blob.name, start, end)
		}
	}
	b.WriteString(")\n")

	goSrc, err := FormatFile(b.Bytes())
	if err != nil {
		return payloadOutput{}, err
	}
	return payloadOutput{goSrc: goSrc, bin: bin.Bytes()}, nil
}
