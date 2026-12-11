// Package featuredir reads and writes a feature folder in any of the three
// forms (ADR-017): Markdown (spec.md and verification.md), YAML
// (feature.yaml) or JSON (feature.json). A folder uses exactly one form.
package featuredir

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"

	"github.com/KshitijV97/craft-rail/internal/feature"
	"github.com/KshitijV97/craft-rail/internal/feature/yamlform"
)

// Form is how a feature folder writes its criteria, links and waivers.
type Form string

// The three forms.
const (
	Markdown Form = "markdown"
	YAML     Form = "yaml"
	JSON     Form = "json"
)

// Forms lists the forms in a fixed order.
var Forms = []Form{Markdown, YAML, JSON}

// File names in a feature folder.
const (
	SpecFile         = "spec.md"
	VerificationFile = "verification.md"
	YAMLFile         = "feature.yaml"
	JSONFile         = "feature.json"
)

// ParseForm reads a form name as given on the command line.
func ParseForm(s string) (Form, error) {
	switch strings.ToLower(s) {
	case "markdown", "md":
		return Markdown, nil
	case "yaml", "yml":
		return YAML, nil
	case "json":
		return JSON, nil
	}
	return "", fmt.Errorf("unknown form %q; expected markdown, yaml or json", s)
}

// Files lists the files a form writes, in a fixed order.
func Files(f Form) []string {
	switch f {
	case Markdown:
		return []string{SpecFile, VerificationFile}
	case YAML:
		return []string{YAMLFile}
	default:
		return []string{JSONFile}
	}
}

// Adopted reports whether dir holds any feature file. A folder without one
// has not adopted the format: it is reported and skipped, not judged
// (ADR-015). A folder with a stray feature.yml counts as adopted, so that
// Detect can explain it.
func Adopted(dir string) bool {
	at := func(name string) string { return filepath.Join(dir, name) }
	if exists(at(YAMLFile)) || exists(at(JSONFile)) || exists(at("feature.yml")) {
		return true
	}
	data, err := os.ReadFile(at(VerificationFile))
	return err == nil && feature.HasLinksHeading(string(data))
}

// Detect reports which form the folder uses. It is an input error if the
// folder holds none, or more than one.
func Detect(dir string) (Form, error) {
	at := func(name string) string { return filepath.Join(dir, name) }
	if exists(at("feature.yml")) {
		return "", &feature.Error{File: at("feature.yml"), Line: 1, Msg: "rename this file to " + YAMLFile}
	}
	var found []Form
	if exists(at(YAMLFile)) {
		found = append(found, YAML)
	}
	if exists(at(JSONFile)) {
		found = append(found, JSON)
	}
	if data, err := os.ReadFile(at(VerificationFile)); err == nil && feature.HasLinksHeading(string(data)) {
		found = append(found, Markdown)
	}
	switch len(found) {
	case 1:
		return found[0], nil
	case 0:
		return "", &feature.Error{File: dir, Line: 1, Msg: fmt.Sprintf(
			"no feature file: expected %s, %s, or a %s with a \"## %s\" heading", YAMLFile, JSONFile, VerificationFile, feature.LinksHeading)}
	}
	names := make([]string, len(found))
	for i, f := range found {
		names[i] = strings.Join(Files(f), " and ")
	}
	sort.Strings(names)
	return "", &feature.Error{File: dir, Line: 1, Msg: "a feature uses exactly one form, but this folder has " + strings.Join(names, ", ")}
}

// Load reads the feature in dir, whatever its form. The folder's name is the
// feature ID; a YAML or JSON file must name the same ID.
func Load(dir string) (feature.Feature, Form, error) {
	form, err := Detect(dir)
	if err != nil {
		return feature.Feature{}, "", err
	}
	id := filepath.Base(filepath.Clean(dir))
	read := func(name string) ([]byte, string, error) {
		path := filepath.Join(dir, name)
		data, err := readCapped(path)
		return data, path, err
	}
	var f feature.Feature
	switch form {
	case Markdown:
		spec, specPath, err := read(SpecFile)
		if err != nil {
			return f, form, err
		}
		ver, verPath, err := read(VerificationFile)
		if err != nil {
			return f, form, err
		}
		f, err = feature.ParseMarkdown(id, spec, specPath, ver, verPath)
		return f, form, err
	case YAML, JSON:
		name := Files(form)[0]
		data, path, err := read(name)
		if err != nil {
			return f, form, err
		}
		if form == YAML {
			f, err = yamlform.Parse(data, path)
		} else {
			f, err = feature.ParseJSON(data, path)
		}
		if err != nil {
			return f, form, err
		}
		if f.ID != id {
			return feature.Feature{}, form, &feature.Error{File: path, Line: 1, Msg: fmt.Sprintf("feature id %q does not match its folder name %q", f.ID, id)}
		}
		return f, form, nil
	}
	return f, form, fmt.Errorf("unknown form %q", form)
}

// Render returns the files of feature f written in form, keyed by file name.
// It parses its own output back and fails if that would not give f again, so
// a conversion never changes what a feature says.
func Render(f feature.Feature, form Form) (map[string][]byte, error) {
	out := map[string][]byte{}
	var back feature.Feature
	var err error
	switch form {
	case Markdown:
		spec, ver, rerr := feature.RenderMarkdown(f)
		if rerr != nil {
			return nil, rerr
		}
		out[SpecFile], out[VerificationFile] = spec, ver
		back, err = feature.ParseMarkdown(f.ID, spec, SpecFile, ver, VerificationFile)
	case YAML:
		out[YAMLFile] = yamlform.Render(f)
		back, err = yamlform.Parse(out[YAMLFile], YAMLFile)
	case JSON:
		out[JSONFile] = feature.RenderJSON(f)
		back, err = feature.ParseJSON(out[JSONFile], JSONFile)
	default:
		return nil, fmt.Errorf("unknown form %q", form)
	}
	if err != nil {
		return nil, fmt.Errorf("internal error: the %s form of %s does not parse back: %w", form, f.ID, err)
	}
	if !reflect.DeepEqual(back, f) {
		return nil, fmt.Errorf("internal error: the %s form of %s does not parse back to the same feature", form, f.ID)
	}
	return out, nil
}

// Write writes feature f in form into dir, creating dir if needed. It never
// overwrites: if dir already holds any feature file, nothing is written.
func Write(dir string, f feature.Feature, form Form) ([]string, error) {
	files, err := Render(f, form)
	if err != nil {
		return nil, err
	}
	for _, name := range []string{SpecFile, VerificationFile, YAMLFile, JSONFile, "feature.yml"} {
		if exists(filepath.Join(dir, name)) {
			return nil, fmt.Errorf("%s already exists; choose an output folder without feature files", filepath.Join(dir, name))
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	var written []string
	for _, name := range Files(form) {
		path := filepath.Join(dir, name)
		if err := writeNew(path, files[name]); err != nil {
			return written, err
		}
		written = append(written, path)
	}
	return written, nil
}

func writeNew(path string, data []byte) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	if _, err := file.Write(data); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// readCapped reads a file of at most feature.MaxInputBytes.
func readCapped(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, &feature.Error{File: path, Line: 1, Msg: "file is missing"}
		}
		return nil, &feature.Error{File: path, Line: 1, Msg: "cannot read file: " + err.Error()}
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, feature.MaxInputBytes+1))
	if err != nil {
		return nil, &feature.Error{File: path, Line: 1, Msg: "cannot read file: " + err.Error()}
	}
	if len(data) > feature.MaxInputBytes {
		return nil, &feature.Error{File: path, Line: 1, Msg: fmt.Sprintf("file is larger than %d bytes", feature.MaxInputBytes)}
	}
	return data, nil
}
