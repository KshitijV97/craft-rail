package schema

import (
	"encoding/json"
	"os"
	"regexp"
	"slices"
	"testing"
)

type defs struct {
	CriterionID struct {
		Pattern string `json:"pattern"`
	} `json:"criterionId"`
	CheckID struct {
		Pattern string `json:"pattern"`
	} `json:"checkId"`
	Level struct {
		Enum []string `json:"enum"`
	} `json:"level"`
}

type schemaDoc struct {
	Properties struct {
		SchemaVersion struct {
			Const string `json:"const"`
		} `json:"schemaVersion"`
	} `json:"properties"`
	Defs defs `json:"$defs"`
}

type example struct {
	SchemaVersion string `json:"schemaVersion"`
	Criteria      []struct {
		ID    string `json:"id"`
		Level string `json:"level"`
	} `json:"criteria"`
	Links []struct {
		Criterion string `json:"criterion"`
		Check     string `json:"check"`
		Level     string `json:"level"`
	} `json:"links"`
	Waivers []struct {
		Criterion string `json:"criterion"`
	} `json:"waivers"`
}

func loadSchema(t *testing.T) schemaDoc {
	t.Helper()
	var s schemaDoc
	if err := json.Unmarshal(Feature, &s); err != nil {
		t.Fatalf("embedded schema is not valid JSON: %v", err)
	}
	return s
}

func TestSchemaDeclaresTheLevelsFromADR009(t *testing.T) {
	s := loadSchema(t)
	want := []string{"unit", "component", "integration", "acceptance", "contract", "architecture", "non-functional"}
	if !slices.Equal(s.Defs.Level.Enum, want) {
		t.Errorf("level enum = %v, want %v", s.Defs.Level.Enum, want)
	}
}

// The draft has no Go validator yet, so this checks the example against the
// schema's own patterns and enums. M1 replaces it with full parsing.
func TestExampleMatchesSchemaPatterns(t *testing.T) {
	s := loadSchema(t)
	raw, err := os.ReadFile("../examples/001-account-recovery.json")
	if err != nil {
		t.Fatal(err)
	}
	var ex example
	if err := json.Unmarshal(raw, &ex); err != nil {
		t.Fatalf("example is not valid JSON: %v", err)
	}

	if ex.SchemaVersion != s.Properties.SchemaVersion.Const {
		t.Errorf("schemaVersion = %q, want %q", ex.SchemaVersion, s.Properties.SchemaVersion.Const)
	}
	idRe := regexp.MustCompile(s.Defs.CriterionID.Pattern)
	checkRe := regexp.MustCompile(s.Defs.CheckID.Pattern)
	known := map[string]bool{}

	for _, c := range ex.Criteria {
		known[c.ID] = true
		if !idRe.MatchString(c.ID) {
			t.Errorf("criterion id %q does not match %s", c.ID, idRe)
		}
		if !slices.Contains(s.Defs.Level.Enum, c.Level) {
			t.Errorf("criterion %s level %q is not a known level", c.ID, c.Level)
		}
	}
	for _, l := range ex.Links {
		if !known[l.Criterion] {
			t.Errorf("link refers to unknown criterion %q", l.Criterion)
		}
		if !checkRe.MatchString(l.Check) {
			t.Errorf("link check %q does not match %s", l.Check, checkRe)
		}
		if !slices.Contains(s.Defs.Level.Enum, l.Level) {
			t.Errorf("link level %q is not a known level", l.Level)
		}
	}
	for _, w := range ex.Waivers {
		if !known[w.Criterion] {
			t.Errorf("waiver refers to unknown criterion %q", w.Criterion)
		}
	}
}

func TestCheckIDPattern(t *testing.T) {
	re := regexp.MustCompile(loadSchema(t).Defs.CheckID.Pattern)
	for _, ok := range []string{"pkg.Class::test_name", "e2e/reset.spec.ts::signs in"} {
		if !re.MatchString(ok) {
			t.Errorf("%q should be a valid check id", ok)
		}
	}
	for _, bad := range []string{"no-separator", "::missing-classname", "pkg.Class::"} {
		if re.MatchString(bad) {
			t.Errorf("%q should be rejected", bad)
		}
	}
}
