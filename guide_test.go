package craftrail

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/KshitijV97/craft-rail/internal/featuredir"
	"github.com/KshitijV97/craft-rail/internal/status"
)

// constants reads the values of every constant of the named type from
// internal/verdict's source, so a new code can't be added without the guide.
func constants(t *testing.T, typeName string) []string {
	t.Helper()
	files, err := filepath.Glob("internal/verdict/*.go")
	if err != nil {
		t.Fatal(err)
	}
	var values []string
	for _, path := range files {
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			spec, ok := n.(*ast.ValueSpec)
			if !ok {
				return true
			}
			if id, ok := spec.Type.(*ast.Ident); !ok || id.Name != typeName {
				return true
			}
			for _, v := range spec.Values {
				if lit, ok := v.(*ast.BasicLit); ok && lit.Kind == token.STRING {
					if s, _ := strconv.Unquote(lit.Value); s != "" {
						values = append(values, s)
					}
				}
			}
			return true
		})
	}
	return values
}

// section returns the text between "## title" and the next "## " heading.
func section(t *testing.T, title string) string {
	t.Helper()
	_, rest, ok := strings.Cut(text(), "\n## "+title+"\n")
	if !ok {
		t.Fatalf("the guide has no %q section", title)
	}
	body, _, _ := strings.Cut(rest, "\n## ")
	return body
}

func text() string { return strings.ReplaceAll(string(Guide), "\r\n", "\n") }

func TestGuideExplainsEveryCode(t *testing.T) {
	row := regexp.MustCompile("(?m)^\\| `([^`]+)` \\|")
	for _, tt := range []struct {
		section string
		want    []string
	}{
		{"Statuses", constants(t, "Status")},
		{"Reason codes", constants(t, "Reason")},
		{"Writing criteria", constants(t, "Level")},
		{"Exit codes of craftrail status", []string{
			strconv.Itoa(status.ExitSatisfied), strconv.Itoa(status.ExitUnsatisfied),
			strconv.Itoa(status.ExitInvalid), strconv.Itoa(status.ExitAcceptanceChanges)}},
	} {
		if len(tt.want) < 4 {
			t.Fatalf("%s: only found %v in the source", tt.section, tt.want)
		}
		got, want := map[string]bool{}, map[string]bool{}
		for _, m := range row.FindAllStringSubmatch(section(t, tt.section), -1) {
			got[m[1]] = true
		}
		for _, w := range tt.want {
			want[w] = true
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: the guide's table has %v, the code has %v", tt.section, got, want)
		}
	}
}

// The three example forms parse, and describe the same feature.
func TestGuideExamplesAreEquivalent(t *testing.T) {
	// Feature files is the last section. section would stop at the headings
	// inside its Markdown examples.
	_, examples, _ := strings.Cut(text(), "\n## Feature files\n")
	blocks := map[string][]string{}
	for _, m := range regexp.MustCompile("(?ms)^```(\\w+)\n(.*?)^```$").FindAllStringSubmatch(examples, -1) {
		blocks[m[1]] = append(blocks[m[1]], m[2])
	}
	if len(blocks["markdown"]) != 2 || len(blocks["yaml"]) != 1 || len(blocks["json"]) != 1 {
		t.Fatalf("unexpected example blocks: %v", blocks)
	}
	load := func(files map[string]string) any {
		t.Helper()
		dir := filepath.Join(t.TempDir(), "001-account-recovery")
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		for name, data := range files {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		f, _, err := featuredir.Load(dir)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	md := load(map[string]string{featuredir.SpecFile: blocks["markdown"][0], featuredir.VerificationFile: blocks["markdown"][1]})
	if y := load(map[string]string{featuredir.YAMLFile: blocks["yaml"][0]}); !reflect.DeepEqual(md, y) {
		t.Errorf("YAML example differs from Markdown:\n%+v\n%+v", y, md)
	}
	if j := load(map[string]string{featuredir.JSONFile: blocks["json"][0]}); !reflect.DeepEqual(md, j) {
		t.Errorf("JSON example differs from Markdown:\n%+v\n%+v", j, md)
	}
}

// The site publishes the embedded file itself.
func TestSitePublishesTheGuide(t *testing.T) {
	nav, err := os.ReadFile("zensical.toml")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(nav), `= "guide.md"`) {
		t.Error("zensical.toml does not list guide.md, so the site has no guide")
	}
	// The site rewrites ADR numbers, so naming one would make its text differ.
	if strings.Contains(text(), "ADR-") {
		t.Error("the guide names an ADR, which the site would show differently")
	}
}
