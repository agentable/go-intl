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

func renderPayloadFiles(pkg string, table *StringTable, dataFlate bool, blobs ...payloadBlob) (payloadOutput, error) {
	all := make([]payloadBlob, 0, 1+len(blobs))
	if table != nil {
		all = append(all, payloadBlob{name: "_data", bytes: table.Bytes(), flate: dataFlate})
	}
	all = append(all, blobs...)

	var bin bytes.Buffer
	bin.WriteString(binaryPayloadMagic)

	usesCodec := false
	for _, blob := range all {
		if blob.flate || blob.chunked {
			usesCodec = true
			break
		}
	}

	var b bytes.Buffer
	b.WriteString("package ")
	b.WriteString(pkg)
	b.WriteString("\n\nimport (\n\t_ \"embed\"\n")
	if usesCodec {
		b.WriteString("\n\t\"github.com/agentable/go-intl/internal/cldr/codec/flateblob\"\n")
	}
	b.WriteString(")\n\n//go:embed data.bin\nvar _payload string\n\nvar (\n")

	for _, blob := range all {
		start := bin.Len()
		switch {
		case blob.chunked:
			bin.Write(blob.bytes)
			end := bin.Len()
			fmt.Fprintf(&b, "\t%s = flateblob.NewChunked(_payload[%d:%d])\n", blob.name, start, end)
		case blob.flate:
			compressed, err := compressFlate(blob.bytes)
			if err != nil {
				return payloadOutput{}, fmt.Errorf("compress %s.%s: %w", pkg, blob.name, err)
			}
			bin.Write(compressed)
			end := bin.Len()
			fmt.Fprintf(&b, "\t%s = flateblob.New(_payload[%d:%d], %d)\n", blob.name, start, end, len(blob.bytes))
		default:
			bin.Write(blob.bytes)
			end := bin.Len()
			fmt.Fprintf(&b, "\t%s = _payload[%d:%d]\n", blob.name, start, end)
		}
	}
	b.WriteString(")\n")

	goSrc, err := FormatFile(b.Bytes())
	if err != nil {
		return payloadOutput{}, err
	}
	return payloadOutput{goSrc: goSrc, bin: bin.Bytes()}, nil
}
