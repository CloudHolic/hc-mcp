// Package hcmcp holds the files that ship inside the hc-mcp executable.
package hcmcp

import "embed"

// ModPrompt is MOD_PROMPT.md, the prompt that builds the herdr-app mod for this version.
//
//go:embed MOD_PROMPT.md
var ModPrompt string

// IconSVG is assets/icon.svg, the hc-mcp icon embedded in MCP server metadata.
//
//go:embed assets/icon.svg
var IconSVG []byte

// Locales holds the bundled monitor mod locale files under locales/*.json.
//
//go:embed locales/*.json
var Locales embed.FS
