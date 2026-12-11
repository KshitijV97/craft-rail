package yamlform

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/KshitijV97/craft-rail/internal/feature"
	"github.com/KshitijV97/craft-rail/internal/verdict"
)

const head = "schemaVersion: craftrail.feature/1\nfeature:\n  id: 001-x\n  title: T\n"

func TestParseErrors(t *testing.T) {
	tests := []struct{ name, doc, want string }{
		{"empty", "", "f.yaml:1: file is empty"},
		{"syntax", head + "criteria:\n  - id: AC-001\n   level: unit\n", "f.yaml:5: invalid YAML"},
		{"two documents", head + "criteria: [{id: AC-001, level: unit, text: x}]\n---\nfoo: bar\n", "f.yaml:6: a feature file holds one YAML document"},
		{"alias", head + "criteria:\n  - &c {id: AC-001, level: unit, text: x}\n  - *c\n", "f.yaml:7: YAML aliases (*c) are not allowed"},
		{"merge key", head + "criteria:\n  - <<: {id: AC-001}\n    level: unit\n", "f.yaml:6: YAML merge keys (<<) are not allowed"},
		{"custom tag", head + "criteria: !custom [x]\n", "f.yaml:5: custom YAML tag !custom is not allowed"},
		{"implicit number", "schemaVersion: craftrail.feature/1\nfeature:\n  id: 001-x\n  title: 2026\ncriteria: [{id: AC-001, level: unit, text: x}]\n", "f.yaml:4: feature title must be a string, not the number 2026 (quote it to make it a string)"},
		{"implicit boolean", head + "criteria:\n  - id: AC-001\n    level: unit\n    text: true\n", "f.yaml:8: criterion text must be a string, not the boolean true"},
		// YAML 1.2, unlike 1.1, reads yes/no/on/off as strings.
		{"yes stays a string", head + "criteria:\n  - id: AC-001\n    level: unit\n    text: yes\nwaivers: [{criterion: AC-002, approver: a, reason: r, scope: s}]\n", "f.yaml:9: criterion AC-002 is not defined"},
		{"null", head + "criteria:\n  - id: AC-001\n    level:\n    text: x\n", "f.yaml:7: criterion level must be a string, not null"},
		{"unknown field", head + "criteria: [{id: AC-001, level: unit, text: x}]\nstatus: done\n", `f.yaml:6: unknown field "status" in the feature file`},
		{"duplicate field", head + "criteria: [{id: AC-001, level: unit, text: x}]\ncriteria: [{id: AC-002, level: unit, text: y}]\n", `f.yaml:6: duplicate field "criteria"`},
		{"rule error has line", head + "criteria:\n  - {id: AC-001, level: unit, text: x}\nlinks:\n  - {criterion: AC-009, check: 'a::b', level: unit}\n", "f.yaml:8: criterion AC-009 is not defined in this feature"},
		{"not a mapping", "- just\n- a list\n", "f.yaml:1: the feature file must be an object, not a list"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse([]byte(tt.doc), "f.yaml")
			var input *feature.Error
			if !errors.As(err, &input) || !strings.HasPrefix(err.Error(), tt.want) {
				t.Fatalf("err = %v, want an input error starting %q", err, tt.want)
			}
		})
	}
}

func TestRenderRoundTrips(t *testing.T) {
	f := feature.Feature{
		ID:    "004-tricky-values",
		Title: "Values YAML would retype: yes, 1.0, null",
		Criteria: []feature.Criterion{
			{ID: "AC-001", Level: verdict.Unit, Text: "yes"},
			{ID: "AC-002", Level: verdict.NonFunctional, Text: "- starts like a list item: and has a colon #and a hash", RequiredArtifacts: []string{"trace"}},
			{ID: "AC-003", Level: verdict.Unit, Text: "123"},
		},
		Links:   []feature.Link{{Criterion: "AC-001", Check: "'quoted'::name", Level: verdict.Unit}},
		Waivers: []feature.Waiver{{Criterion: "AC-003", Approver: "~", Reason: "null", Scope: "*star"}},
	}
	out := Render(f)
	got, err := Parse(out, "out.yaml")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if !reflect.DeepEqual(got, f) {
		t.Errorf("round trip changed the feature:\n got %#v\nwant %#v\n%s", got, f, out)
	}
}
