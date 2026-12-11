package feature

import (
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/KshitijV97/craft-rail/internal/verdict"
	"github.com/KshitijV97/craft-rail/schema"
)

const (
	goodSpec = "# Title\n\n- `AC-001` (required level: `unit`) Given a, when b, then c.\n"
	linksTop = "## Verification links\n\n| Criterion | Check | Level | Dependencies |\n|---|---|---|---|\n"
	goodLink = "| `AC-001` | `pkg.T::test_a` | `unit` | - |\n"
)

func wantInputError(t *testing.T, err error, want string) {
	t.Helper()
	var input *Error
	if !errors.As(err, &input) {
		t.Fatalf("err = %v, want an input error %q", err, want)
	}
	if !strings.HasPrefix(err.Error(), want) {
		t.Fatalf("err = %q, want it to start with %q", err, want)
	}
}

// Malformed Markdown is rejected with file and line, never guessed around
// (ADR-015, ADR-017).
func TestMarkdownErrors(t *testing.T) {
	tests := []struct {
		name, spec, verification, want string
	}{
		{"no title", "- `AC-001` (required level: `unit`) x\n", linksTop + goodLink, "spec.md:1: spec.md has no level-1 heading"},
		{"no criteria", "# Title\n\nProse only.\n", linksTop, "spec.md:1: feature has no acceptance criteria"},
		{"bullet without level", "# T\n\n- `AC-001` Given a, when b, then c.\n", linksTop, "spec.md:3: criterion has no required level"},
		{"short criterion ID", "# T\n\n- `AC-1` (required level: `unit`) x\n", linksTop, `spec.md:3: criterion ID "AC-1" must be AC- followed by at least three digits`},
		{"unknown level", "# T\n\n- `AC-001` (required level: `e2e`) x\n", linksTop, `spec.md:3: unknown level "e2e"`},
		{"empty text", "# T\n\n- `AC-001` (required level: `unit`)\n", linksTop, "spec.md:3: criterion AC-001 has no text"},
		{"duplicate criterion", goodSpec + "- `AC-001` (required level: `unit`) again\n", linksTop, "spec.md:4: duplicate criterion AC-001 (first defined on line 3)"},
		{"missing links heading", goodSpec, "# Verification\n", "verification.md:1: missing \"## Verification links\" heading"},
		{"duplicate links heading", goodSpec, linksTop + goodLink + "\n" + linksTop, `verification.md:7: duplicate "## Verification links" heading (first on line 1)`},
		{"no table", goodSpec, "## Verification links\n\nNothing here.\n", `verification.md:1: no table under the "## Verification links" heading`},
		{"wrong header", goodSpec, "## Verification links\n\n| Criterion | Check | Level |\n|---|---|---|\n", "verification.md:3: table header must be | Criterion | Check | Level | Dependencies |"},
		{"no separator", goodSpec, "## Verification links\n\n| Criterion | Check | Level | Dependencies |\n", "verification.md:3: table header is not followed by a separator row"},
		{"bad separator", goodSpec, "## Verification links\n\n| Criterion | Check | Level | Dependencies |\n|---|===|---|---|\n", "verification.md:4: malformed table separator row"},
		{"short row", goodSpec, linksTop + "| `AC-001` | `pkg.T::test_a` | `unit` |\n", "verification.md:5: malformed table row: expected 4 cells, got 3"},
		{"second table", goodSpec, linksTop + goodLink + "\n" + "| a | b | c | d |\n", `verification.md:7: a second table under the "## Verification links" heading`},
		{"unknown criterion", goodSpec, linksTop + "| `AC-002` | `pkg.T::test_a` | `unit` | - |\n", "verification.md:5: criterion AC-002 is not defined in this feature"},
		{"criterion not an ID", goodSpec, linksTop + "| first | `pkg.T::test_a` | `unit` | - |\n", `verification.md:5: criterion "first" is not an ID like AC-001`},
		{"empty check", goodSpec, linksTop + "| `AC-001` |  | `unit` | - |\n", "verification.md:5: link for AC-001 has an empty check"},
		{"check without separator", goodSpec, linksTop + "| `AC-001` | test_a | `unit` | - |\n", `verification.md:5: check "test_a" must be <JUnit classname>::<JUnit name>`},
		{"integration without dependencies", goodSpec, linksTop + "| `AC-001` | `pkg.T::test_a` | `integration` | n/a |\n", "verification.md:5: an integration link needs dependencies"},
		{"duplicate link", goodSpec, linksTop + goodLink + goodLink, `verification.md:6: duplicate link for AC-001 and check "pkg.T::test_a" (first on line 5)`},
		{"waiver empty reason", goodSpec, linksTop + "\n## Waivers\n\n| Criterion | Approver | Reason | Scope |\n|---|---|---|---|\n| `AC-001` | Owner |  | Now |\n", "verification.md:10: waiver for AC-001 has an empty reason"},
		{"duplicate waiver", goodSpec, linksTop + "\n## Waivers\n\n| Criterion | Approver | Reason | Scope |\n|---|---|---|---|\n| `AC-001` | O | R | S |\n| `AC-001` | O | R | S |\n", "verification.md:11: duplicate waiver for AC-001 (first on line 10)"},
		{"invalid UTF-8", "# T\xff", linksTop, "spec.md:1: file is not valid UTF-8"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseMarkdown("001-x", []byte(tt.spec), "spec.md", []byte(tt.verification), "verification.md")
			wantInputError(t, err, tt.want)
		})
	}
}

func TestMarkdownGrammar(t *testing.T) {
	spec := "\ufeff# My feature #\r\n\r\n" +
		"- `AC-001` (required level: `unit`) Given a,\r\n" +
		"  when b,\r\n" +
		"\tthen c.\r\n" +
		"  - a nested note is not part of the text\r\n" +
		"~~~\r\n- `AC-1` not parsed inside a fence\r\n~~~\r\n" +
		"+ `AC-002` (required level: `contract`)   Spaces are trimmed.   \r\n"
	verification := "## Verification links\n\n" +
		"| Criterion | Check | Level | Dependencies |\n" +
		"|:--|:-:|--:|---|\n" +
		"| AC-001 | `a.B::c \\| d` | unit | — |\n" +
		"| `AC-002` | `pact::provider` | `contract` | Real broker |\n"
	got, err := ParseMarkdown("007-grammar", []byte(spec), "spec.md", []byte(verification), "verification.md")
	if err != nil {
		t.Fatal(err)
	}
	want := Feature{
		ID:    "007-grammar",
		Title: "My feature",
		Criteria: []Criterion{
			{ID: "AC-001", Level: verdict.Unit, Text: "Given a, when b, then c."},
			{ID: "AC-002", Level: verdict.Contract, Text: "Spaces are trimmed."},
		},
		Links: []Link{
			{Criterion: "AC-001", Check: "a.B::c | d", Level: verdict.Unit},
			{Criterion: "AC-002", Check: "pact::provider", Level: verdict.Contract, Dependencies: "Real broker"},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %#v\nwant %#v", got, want)
	}
}

func TestJSONErrors(t *testing.T) {
	ok := `"schemaVersion": "craftrail.feature/1", "feature": {"id": "001-x", "title": "T"}`
	crit := `{"id": "AC-001", "level": "unit", "text": "x"}`
	tests := []struct{ name, doc, want string }{
		{"syntax", "{\n  \"schemaVersion\": \n}", "f.json:3: invalid JSON"},
		{"truncated", "{\n", "f.json:2: invalid JSON"},
		{"not an object", "[]", "f.json:1: the feature file must be an object, not a list"},
		{"trailing content", "{" + ok + ", \"criteria\": [" + crit + "]}\n{}", "f.json:2: unexpected content after the JSON document"},
		{"wrong version", `{"schemaVersion": "craftrail.feature/2", "feature": {"id": "001-x", "title": "T"}, "criteria": [` + crit + `]}`, `f.json:1: schemaVersion is "craftrail.feature/2"`},
		{"missing criteria", "{" + ok + "}", `f.json:1: the feature file is missing required field "criteria"`},
		{"empty criteria", "{" + ok + `, "criteria": []}`, "f.json:1: criteria must list at least one criterion"},
		{"unknown field", "{" + ok + ",\n \"criteria\": [" + crit + "],\n \"status\": \"done\"}", `f.json:3: unknown field "status" in the feature file`},
		{"duplicate field", "{" + ok + ",\n \"criteria\": [" + crit + "],\n \"criteria\": [" + crit + "]}", `f.json:3: duplicate field "criteria" in the feature file (first on line 2)`},
		{"number for string", "{" + ok + `, "criteria": [{"id": "AC-001", "level": "unit", "text": 7}]}`, "f.json:1: criterion text must be a string, not a number"},
		{"null for string", "{" + ok + `, "criteria": [{"id": "AC-001", "level": null, "text": "x"}]}`, "f.json:1: criterion level must be a string, not null"},
		{"criterion line", "{" + ok + ",\n\"criteria\": [\n" + crit + ",\n" + crit + "\n]}", "f.json:4: duplicate criterion AC-001 (first defined on line 3)"},
		{"bad feature id", `{"schemaVersion": "craftrail.feature/1", "feature": {"id": "Checkout", "title": "T"}, "criteria": [` + crit + `]}`, `f.json:1: feature ID "Checkout" must be the folder name`},
		{"artifact twice", "{" + ok + `, "criteria": [{"id": "AC-001", "level": "unit", "text": "x", "requiredArtifacts": ["trace", "trace"]}]}`, `f.json:1: criterion AC-001 lists artifact kind "trace" twice`},
		{"link line", "{" + ok + `, "criteria": [` + crit + "],\n\"links\": [\n" + `{"criterion": "AC-001", "check": "a::b", "level": "integration"}` + "\n]}", "f.json:3: an integration link needs dependencies"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseJSON([]byte(tt.doc), "f.json")
			wantInputError(t, err, tt.want)
		})
	}
}

// The Go rules match schema/feature.schema.json, so the published schema and
// the parsers cannot drift apart.
func TestRulesMatchSchema(t *testing.T) {
	var s struct {
		Required   []string                   `json:"required"`
		Properties map[string]json.RawMessage `json:"properties"`
		Defs       map[string]struct {
			Enum       []string                   `json:"enum"`
			Pattern    string                     `json:"pattern"`
			Required   []string                   `json:"required"`
			Properties map[string]json.RawMessage `json:"properties"`
		} `json:"$defs"`
	}
	if err := json.Unmarshal(schema.Feature, &s); err != nil {
		t.Fatal(err)
	}
	var meta struct {
		Properties struct {
			SchemaVersion struct {
				Const string `json:"const"`
			} `json:"schemaVersion"`
			Feature struct {
				Required   []string `json:"required"`
				Properties map[string]struct {
					Pattern string `json:"pattern"`
				} `json:"properties"`
			} `json:"feature"`
			Criteria struct {
				Items struct {
					Properties struct {
						RequiredArtifacts struct {
							Items struct {
								Pattern string `json:"pattern"`
							} `json:"items"`
						} `json:"requiredArtifacts"`
					} `json:"properties"`
				} `json:"items"`
			} `json:"criteria"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(schema.Feature, &meta); err != nil {
		t.Fatal(err)
	}
	keys := func(m map[string]json.RawMessage) []string {
		var out []string
		for k := range m {
			out = append(out, k)
		}
		sort.Strings(out)
		return out
	}
	all := func(f fieldSet) []string {
		out := append(append([]string{}, f.required...), f.optional...)
		sort.Strings(out)
		return out
	}
	sorted := func(in []string) []string { out := slices.Clone(in); sort.Strings(out); return out }

	if meta.Properties.SchemaVersion.Const != SchemaVersion {
		t.Errorf("schemaVersion const = %q, want %q", meta.Properties.SchemaVersion.Const, SchemaVersion)
	}
	checks := []struct {
		name      string
		set       fieldSet
		required  []string
		propNames []string
	}{
		{"top", topFields, s.Required, keys(s.Properties)},
		{"feature", featureFields, meta.Properties.Feature.Required, func() []string {
			var out []string
			for k := range meta.Properties.Feature.Properties {
				out = append(out, k)
			}
			sort.Strings(out)
			return out
		}()},
		{"criterion", criterionFields, s.Defs["criterion"].Required, keys(s.Defs["criterion"].Properties)},
		{"link", linkFields, s.Defs["link"].Required, keys(s.Defs["link"].Properties)},
		{"waiver", waiverFields, s.Defs["waiver"].Required, keys(s.Defs["waiver"].Properties)},
	}
	for _, c := range checks {
		if !reflect.DeepEqual(sorted(c.set.required), sorted(c.required)) {
			t.Errorf("%s required = %v, schema says %v", c.name, c.set.required, c.required)
		}
		if !reflect.DeepEqual(all(c.set), c.propNames) {
			t.Errorf("%s fields = %v, schema says %v", c.name, all(c.set), c.propNames)
		}
	}

	var levels []string
	for _, l := range verdict.Levels {
		levels = append(levels, string(l))
	}
	if !reflect.DeepEqual(levels, s.Defs["level"].Enum) {
		t.Errorf("levels = %v, schema enum = %v", levels, s.Defs["level"].Enum)
	}
	for name, got := range map[string]string{
		"criterionId": criterionIDPattern.String(),
		"checkId":     checkIDPattern.String(),
	} {
		if want := s.Defs[name].Pattern; got != want {
			t.Errorf("%s pattern = %q, schema = %q", name, got, want)
		}
	}
	if got, want := featureIDPattern.String(), meta.Properties.Feature.Properties["id"].Pattern; got != want {
		t.Errorf("feature id pattern = %q, schema = %q", got, want)
	}
	if got, want := artifactPattern.String(), meta.Properties.Criteria.Items.Properties.RequiredArtifacts.Items.Pattern; want != "" && got != want {
		t.Errorf("artifact pattern = %q, schema = %q", got, want)
	}
}
