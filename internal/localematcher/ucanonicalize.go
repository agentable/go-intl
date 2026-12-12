package localematcher

import "github.com/agentable/go-intl/internal/localeid"

func InsertUnicodeExtensionAndCanonicalize(loc string, keywords []localeid.UnicodeKeyword) string {
	if len(keywords) == 0 {
		return loc
	}
	return localeid.InsertUnicodeExtension(loc, nil, keywords)
}
