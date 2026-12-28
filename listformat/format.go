package listformat

import (
	"fmt"
	"slices"

	cldrlist "github.com/agentable/go-intl/internal/cldr/list"
	"github.com/agentable/go-intl/internal/pattern"
)

// Part is one element or literal segment of a formatted list.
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
	before, after pattern.Pattern
	literalBytes  int
}

func (t *listTemplate) partCount() int {
	return len(t.before) + len(t.after)
}

func compileListTemplates(pat cldrlist.ListPattern, dataLocale string) (*listTemplates, error) {
	pair, err := compileContextualListTemplate(pat.Pair, dataLocale)
	if err != nil {
		return nil, fmt.Errorf("listformat: %s pair: %w", dataLocale, err)
	}
	start, err := compileListTemplate(pat.Start)
	if err != nil {
		return nil, fmt.Errorf("listformat: %s start: %w", dataLocale, err)
	}
	middle, err := compileListTemplate(pat.Middle)
	if err != nil {
		return nil, fmt.Errorf("listformat: %s middle: %w", dataLocale, err)
	}
	end, err := compileContextualListTemplate(pat.End, dataLocale)
	if err != nil {
		return nil, fmt.Errorf("listformat: %s end: %w", dataLocale, err)
	}
	return &listTemplates{pair: pair, start: start, middle: middle, end: end}, nil
}

func compileListTemplate(text string) (listTemplate, error) {
	parts, err := pattern.PartitionList(text)
	if err != nil {
		return listTemplate{}, err
	}
	var template listTemplate
	for i, part := range parts {
		if part.Type == "1" {
			template.before, template.after = parts[:i], parts[i+1:]
		}
		template.literalBytes += len(part.Value)
	}
	return template, nil
}

// AppendFormat appends the formatted list to dst and returns the extended slice.
func (f *ListFormat) AppendFormat(dst []byte, list []string) []byte {
	switch len(list) {
	case 0:
		return dst
	case 1:
		return append(dst, list[0]...)
	}
	return f.templates.appendFormatted(dst, list)
}

// Format joins the elements with localized separators, preserving their text.
// An empty list returns the empty string.
func (f *ListFormat) Format(list []string) string {
	switch len(list) {
	case 0:
		return ""
	case 1:
		return list[0]
	}
	var stack [128]byte
	return string(f.templates.appendFormatted(stack[:0], list))
}

// FormatToParts separates elements from literal text. An empty list returns
// a non-nil empty slice. A single empty string produces one element part.
func (f *ListFormat) FormatToParts(list []string) []Part {
	switch len(list) {
	case 0:
		return []Part{}
	case 1:
		return []Part{{Type: PartElement, Value: list[0]}}
	}
	return f.templates.renderParts(list)
}

func (t *listTemplates) appendFormatted(dst []byte, list []string) []byte {
	last := list[len(list)-1]
	var start, end *listTemplate
	var middle []string
	if len(list) == 2 {
		end = t.pair.forElement(last)
	} else {
		start = &t.start
		middle = list[1 : len(list)-2]
		end = t.end.forElement(last)
	}
	size := len(middle)*t.middle.literalBytes + end.literalBytes
	if start != nil {
		size += start.literalBytes
	}
	for _, element := range list {
		size += len(element)
	}
	dst = slices.Grow(dst, size)
	appendPattern := func(pat pattern.Pattern, first string) {
		for _, p := range pat {
			if p.Type == "0" {
				dst = append(dst, first...)
			} else {
				dst = append(dst, p.Value...)
			}
		}
	}
	if start != nil {
		appendPattern(start.before, list[0])
	}
	for _, element := range middle {
		appendPattern(t.middle.before, element)
	}
	appendPattern(end.before, list[len(list)-2])
	dst = append(dst, last...)
	appendPattern(end.after, list[len(list)-2])
	if len(t.middle.after) != 0 {
		for _, m := range slices.Backward(middle) {
			appendPattern(t.middle.after, m)
		}
	}
	if start != nil {
		appendPattern(start.after, list[0])
	}
	return dst
}

func (t *listTemplates) renderParts(list []string) []Part {
	last := list[len(list)-1]
	var start, end *listTemplate
	var middle []string
	if len(list) == 2 {
		end = t.pair.forElement(last)
	} else {
		start = &t.start
		middle = list[1 : len(list)-2]
		end = t.end.forElement(last)
	}
	count := len(middle)*t.middle.partCount() + end.partCount() + 1
	if start != nil {
		count += start.partCount()
	}
	parts := make([]Part, 0, count)
	appendPattern := func(pat pattern.Pattern, first string) {
		for _, p := range pat {
			if p.Type == "0" {
				parts = append(parts, Part{Type: PartElement, Value: first})
			} else {
				parts = append(parts, Part{Type: PartLiteral, Value: p.Value})
			}
		}
	}
	if start != nil {
		appendPattern(start.before, list[0])
	}
	for _, element := range middle {
		appendPattern(t.middle.before, element)
	}
	appendPattern(end.before, list[len(list)-2])
	parts = append(parts, Part{Type: PartElement, Value: last})
	appendPattern(end.after, list[len(list)-2])
	if len(t.middle.after) != 0 {
		for _, m := range slices.Backward(middle) {
			appendPattern(t.middle.after, m)
		}
	}
	if start != nil {
		appendPattern(start.after, list[0])
	}
	return parts
}
