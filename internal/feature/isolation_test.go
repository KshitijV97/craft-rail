package feature

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The YAML library is confined to the yamlform package (ADR-016, ADR-017):
// neither this package nor the verdict core may import it, directly or
// through yamlform.
func TestYAMLLibraryIsIsolated(t *testing.T) {
	for _, dir := range []string{".", filepath.Join("..", "verdict")} {
		files, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range files {
			f, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
			if err != nil {
				t.Fatal(err)
			}
			for _, imp := range f.Imports {
				path, _ := strconv.Unquote(imp.Path.Value)
				if strings.Contains(path, "yaml") {
					t.Errorf("%s imports %s", file, path)
				}
			}
		}
	}
}
