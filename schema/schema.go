// Package schema embeds the JSON Schema for CraftRail feature files.
//
// The parsers in internal/feature follow it, and a test there keeps their
// fields, patterns and levels in step with it (ADR-017). It stays a draft
// until the M1 contract is released.
package schema

import _ "embed"

// Feature is the JSON Schema (draft 2020-12) for one feature's criteria,
// verification links and waivers.
//
//go:embed feature.schema.json
var Feature []byte
