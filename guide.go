// Package craftrail embeds the agent guide. It sits at the repository root
// because go:embed cannot reach a parent folder, and docs/guide.md is both
// the site's page and the text "craftrail guide" prints: there is one copy.
package craftrail

import _ "embed"

// Guide is docs/guide.md, the guide for coding agents, for this version.
//
//go:embed docs/guide.md
var Guide []byte
