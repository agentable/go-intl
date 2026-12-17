package listformat

import (
	"fmt"
	"slices"
	"strings"

	cldrlist "github.com/agentable/go-intl/internal/cldr/list"
	"github.com/agentable/go-intl/internal/ecma402"
)

type Part struct {
	Type  PartType `json:"type"`
	Value string   `json:"value"`
}

type listTemplates struct {
	pair   contextualListTemplate
	start  listTemplate
	middle listTemplate
	end    contextualListTemplate
}

type listTemplate struct {
	before, after ecma402.Pattern
	literalBytes  int
}

func (t *listTemplate) partCount() int {
	return len(t.before) + len(t.after)
}

func compileListTemplates(pattern cldrlist.ListPattern, dataLocale string) listTemplates {
	return listTemplates{
		pair:   compileContextualListTemplate(pattern.Pair, dataLocale),
		start:  compileListTemplate(pattern.Start),
		middle: compileListTemplate(pattern.Middle),
		end:    compileContextualListTemplate(pattern.End, dataLocale),
	}
}

// compileListTemplate parses a generated CLDR list pattern at construction. The
// generator validates every pattern (tools/gen-cldr/cldr/list_patterns.go
// validateListPattern), so a parse failure means the embedded data is corrupt —
// a broken invariant we fail loudly on (Must* idiom) rather than silently
// degrading to empty output.
func compileListTemplate(text string) listTemplate {
	parts, err := ecma402.PartitionPattern(text)
	if err != nil {
		panic(fmt.Errorf("listformat: malformed embedded CLDR list pattern: %w", err))
	}
	var template listTemplate
	for i, part := range parts {
		if part.Type == ecma402.PatternPartPlaceholder1 {
			template.before, template.after = parts[:i], parts[i+1:]
		}
		template.literalBytes += len(part.Value)
	}
	return template
}

// Format concatenates the values from the same partition as FormatToParts.
func (f *ListFormat) Format(list []string) string {
	switch len(list) {
	case 0:
		return ""
	case 1:
		return list[0]
	}
	var text strings.Builder
	f.templates.render(list, &text)
	return text.String()
}

func (f *ListFormat) FormatToParts(list []string) []Part {
	switch len(list) {
	case 0:
		return []Part{}
	case 1:
		return []Part{{Type: PartElement, Value: list[0]}}
	}
	return f.templates.render(list, nil)
}

func (t *listTemplates) render(list []string, text *strings.Builder) []Part {
	last := list[len(list)-1]
	var start, end *listTemplate
	var middle []string
	if len(list) == 2 {
		start = &listTemplate{}
		end = t.pair.forElement(last)
	} else {
		start = &t.start
		middle = list[1 : len(list)-2]
		end = t.end.forElement(last)
	}
	var parts []Part
	if text != nil {
		size := start.literalBytes + len(middle)*t.middle.literalBytes + end.literalBytes
		for _, element := range list {
			size += len(element)
		}
		text.Grow(size)
	} else {
		count := start.partCount() + len(middle)*t.middle.partCount() + end.partCount() + 1
		parts = make([]Part, 0, count)
	}
	emit := func(part Part) {
		if text != nil {
			text.WriteString(part.Value)
		} else {
			parts = append(parts, part)
		}
	}
	write := func(pattern ecma402.Pattern, first string) {
		for _, part := range pattern {
			emit(listPatternPart(part, first))
		}
	}
	// Each {1} wraps the remaining list. Emit the prefixes from the outside in,
	// then the suffixes from the inside out, preserving order within each side.
	write(start.before, list[0])
	for _, element := range middle {
		write(t.middle.before, element)
	}
	write(end.before, list[len(list)-2])
	emit(Part{Type: PartElement, Value: last})
	write(end.after, list[len(list)-2])
	if len(t.middle.after) != 0 {
		for _, m := range slices.Backward(middle) {
			write(t.middle.after, m)
		}
	}
	write(start.after, list[0])
	return parts
}

func listPatternPart(part ecma402.Part, first string) Part {
	if part.Type == ecma402.PatternPartPlaceholder0 {
		return Part{Type: PartElement, Value: first}
	}
	return Part{Type: PartLiteral, Value: part.Value}
}
