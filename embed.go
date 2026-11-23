// Package hcmcp holds the files that ship inside the hc-mcp executable.
package hcmcp

import _ "embed"

// ModPrompt is MOD_PROMPT.md, the prompt that builds the herdr-app mod for this version.
//
//go:embed MOD_PROMPT.md
var ModPrompt string
