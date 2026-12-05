package display

// ProviderOrder is the presentation order, kept in step with usage.Registry.
func ProviderOrder() []string {
	return []string{"claude", "codex", "opencode-go", "grok-build"}
}

var providerGlyphs = map[string]string{
	"claude":      "◆",
	"codex":       "●",
	"opencode-go": "○",
	"grok-build":  "▲",
}

// ProviderGlyph identifies a provider on dashboard cards.
func ProviderGlyph(id string) string {
	if glyph, ok := providerGlyphs[id]; ok {
		return glyph
	}
	return "•"
}
