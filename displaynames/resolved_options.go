package displaynames

import "github.com/agentable/go-intl/locale"

// ResolvedOptions reports the resolved configuration of a [DisplayNames].
type ResolvedOptions struct {
	Locale   locale.Locale `json:"locale"`
	Style    Style         `json:"style"`
	Type     Type          `json:"type"`
	Fallback Fallback      `json:"fallback"`
	// LanguageDisplay is empty when Type != Language.
	LanguageDisplay LanguageDisplay `json:"languageDisplay,omitempty"`
}

// ResolvedOptions returns the resolved configuration of d.
func (d *DisplayNames) ResolvedOptions() ResolvedOptions {
	return d.resolved
}
