package codegen

// domain describes one CLDR semantic domain emitted as data.go + data.bin.
type domain struct {
	pkg  string
	emit func(input RuntimeInput) (payloadOutput, error)
}

var domains = [...]domain{
	{pkg: "unit", emit: encodeUnits},
	{pkg: "date", emit: encodeDates},
	{pkg: "relativetime", emit: encodeRelativeTime},
	{pkg: "currency", emit: encodeCurrencies},
	{pkg: "number", emit: encodeNumbers},
	{pkg: "list", emit: encodeList},
	{pkg: "timezone", emit: encodeTimezone},
	{pkg: "displaynames", emit: encodeDisplayNames},
}

func (d domain) payloadFile() string {
	return d.pkg + "/data.go"
}

func (d domain) payloadBinFile() string {
	return d.pkg + "/data.bin"
}

func renderDomainFiles(input RuntimeInput) ([]generatedFile, error) {
	files := make([]generatedFile, 0, len(domains)*2)
	for _, d := range domains[:] {
		out, err := d.emit(input)
		name := d.payloadFile()
		if err != nil {
			return nil, renderCLDRFileError(name, err)
		}
		files = append(files,
			generatedFile{name: name, src: out.goSrc},
			generatedFile{name: d.payloadBinFile(), src: out.bin},
		)
	}
	return files, nil
}
