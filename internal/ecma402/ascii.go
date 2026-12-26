package ecma402

const asciiCaseOffset byte = 'a' - 'A'

func isASCIIAlpha(value string) bool {
	for i := range len(value) {
		if !isASCIIAlphaByte(value[i]) {
			return false
		}
	}
	return true
}

func isASCIIAlphaByte(value byte) bool {
	return isASCIIUpperByte(value) || isASCIILowerByte(value)
}

func isASCIIUpperByte(value byte) bool {
	return value >= 'A' && value <= 'Z'
}

func isASCIILowerByte(value byte) bool {
	return value >= 'a' && value <= 'z'
}

func asciiUpper(value string) string {
	for i := range len(value) {
		if isASCIILowerByte(value[i]) {
			return asciiUpperFrom(value, i)
		}
	}
	return value
}

func asciiUpperFrom(value string, start int) string {
	out := []byte(value)
	for i := start; i < len(out); i++ {
		if isASCIILowerByte(out[i]) {
			out[i] -= asciiCaseOffset
		}
	}
	return string(out)
}
