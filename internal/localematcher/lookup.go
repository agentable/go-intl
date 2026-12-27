package localematcher

import (
	"strings"

	"github.com/agentable/go-intl/internal/localeid"
)

func truncationPosition(locale string) int {
	pos := strings.LastIndex(locale, "-")
	for pos >= 2 && locale[pos-2] == '-' {
		pos -= 2
	}
	return pos
}

func removeUnicodeExtension(locale string) (string, string) {
	base, extension, err := localeid.RemoveUnicodeExtension(locale)
	if err != nil {
		return locale, ""
	}
	return base, extension
}
