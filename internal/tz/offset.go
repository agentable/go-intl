package tz

import "strings"

const unicodeMinus = "\u2212"

func ParseOffsetString(s string) (int64, error) {
	minutes, err := parseOffsetMinutes(s)
	return int64(minutes) * 60_000, err
}

func CanonicalOffsetString(s string) (string, error) {
	minutes, err := parseOffsetMinutes(s)
	if err != nil {
		return "", err
	}
	return canonicalOffsetString(minutes), nil
}

func isOffsetName(s string) bool {
	if s == "" {
		return false
	}
	return s[0] == '+' || s[0] == '-' || strings.HasPrefix(s, unicodeMinus)
}

func canonicalOffsetString(minutes int) string {
	sign := byte('+')
	if minutes < 0 {
		sign = '-'
		minutes = -minutes
	}
	const digits = "0123456789"
	hour, minute := minutes/60, minutes%60
	return string([]byte{sign, digits[hour/10], digits[hour%10], ':', digits[minute/10], digits[minute%10]})
}

func parseOffsetMinutes(s string) (int, error) {
	if !isOffsetName(s) {
		return 0, invalidOffset(s)
	}
	negative := false
	rest := s
	switch {
	case rest[0] == '+':
		rest = rest[1:]
	case rest[0] == '-':
		negative = true
		rest = rest[1:]
	case strings.HasPrefix(rest, unicodeMinus):
		negative = true
		rest = rest[len(unicodeMinus):]
	}
	minuteText := "00"
	switch len(rest) {
	case len("05"):
	case len("0530"):
		minuteText = rest[2:4]
	case len("05:30"):
		if rest[2] != ':' {
			return 0, invalidOffset(s)
		}
		minuteText = rest[3:5]
	default:
		return 0, invalidOffset(s)
	}
	hour, hourOK := parseOffsetPair(rest[0:2])
	minute, minuteOK := parseOffsetPair(minuteText)
	if !hourOK || !minuteOK || hour > 23 || minute > 59 {
		return 0, invalidOffset(s)
	}
	minutes := hour*60 + minute
	if negative {
		minutes = -minutes
	}
	return minutes, nil
}

func parseOffsetPair(s string) (int, bool) {
	tens, ones := s[0]-'0', s[1]-'0'
	if tens > 9 || ones > 9 {
		return 0, false
	}
	return int(tens)*10 + int(ones), true
}
