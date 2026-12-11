// Package schema embeds the JSON Schema for CraftRail feature files.
//
// The schema is a draft until M1 implements the parsers; see ADR-017.
package schema

import _ "embed"

// Feature is the JSON Schema (draft 2020-12) for one feature's criteria,
// verification links and waivers.
//
//go:embed feature.schema.json
var Feature []byte
