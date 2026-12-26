package codegen

import (
	"testing"

	"github.com/agentable/go-intl/tools/gen-cldr/cldr"
)

func TestAppendDayPeriodRange(t *testing.T) {
	t.Parallel()

	var e blobEncoder
	appendDayPeriodRange(&e, cldr.DayPeriodRange{
		From: 2,
		To:   5,
		Type: "am",
	})

	assertBytesEqual(t, "appendDayPeriodRange() bytes", e.bytes(), []byte{2, 5, 2, 'a', 'm'})
}

func TestEncodeCalendarNames(t *testing.T) {
	t.Parallel()

	var e blobEncoder
	encodeCalendarNames(&e, cldr.CalendarNames{
		Eras:       []string{"e"},
		Months:     []string{"m"},
		Weekdays:   []string{"w"},
		DayPeriods: []string{"d"},
	})

	assertBytesEqual(t, "encodeCalendarNames() bytes", e.bytes(), []byte{1, 1, 'e', 1, 1, 'm', 1, 1, 'w', 1, 1, 'd'})
}

func TestEncodeIndexedIntervalSkeletons(t *testing.T) {
	t.Parallel()

	keyIndex := map[string]uint64{"Hm": 0, "H": 1, "yMd": 2, "d": 3}
	var e blobEncoder
	appendIndexedKeyMap(&e, map[string]map[string]string{
		"yMd": {"d": "a"},
		"Hm":  {"H": "bb"},
	}, keyIndex, func(intervals map[string]string) {
		appendIndexedStringMap(&e, intervals, keyIndex)
	})

	want := []byte{
		2,
		0, 1, 1, 2, 'b', 'b',
		2, 1, 3, 1, 'a',
	}
	assertBytesEqual(t, "appendIndexedKeyMap() bytes", e.bytes(), want)
}
