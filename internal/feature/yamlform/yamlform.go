// Package yamlform parses and writes the YAML form of a feature (ADR-017).
//
// It is the only package that imports the pinned YAML library
// (go.yaml.in/yaml/v3), so the library stays out of the feature model and the
// verdict core (ADR-016). The document is read into feature.Nodes and mapped
// by feature.FromTree, so YAML and JSON share every rule and message.
//
// The accepted YAML is a strict subset: one document, block or flow mappings
// and sequences, and strings. Aliases, merge keys, custom tags and non-string
// scalars where a string is expected are errors, so a value never changes
// meaning through YAML's implicit typing.
package yamlform

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"unicode/utf8"

	"go.yaml.in/yaml/v3"

	"github.com/KshitijV97/craft-rail/internal/feature"
)

// Parse parses the YAML form of a feature. path labels error messages.
func Parse(data []byte, path string) (feature.Feature, error) {
	if len(data) > feature.MaxInputBytes {
		return feature.Feature{}, &feature.Error{File: path, Line: 1, Msg: fmt.Sprintf("file is larger than %d bytes", feature.MaxInputBytes)}
	}
	if !utf8.Valid(data) {
		return feature.Feature{}, &feature.Error{File: path, Line: 1, Msg: "file is not valid UTF-8"}
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	var doc yaml.Node
	if err := dec.Decode(&doc); err != nil {
		if err == io.EOF {
			return feature.Feature{}, &feature.Error{File: path, Line: 1, Msg: "file is empty"}
		}
		return feature.Feature{}, &feature.Error{File: path, Line: errorLine(err), Msg: "invalid YAML: " + errorText(err)}
	}
	var extra yaml.Node
	if err := dec.Decode(&extra); err != io.EOF {
		line := extra.Line
		if err != nil {
			line = errorLine(err)
		}
		return feature.Feature{}, &feature.Error{File: path, Line: line, Msg: "a feature file holds one YAML document; found a second"}
	}
	root, err := convert(&doc, path)
	if err != nil {
		return feature.Feature{}, err
	}
	return feature.FromTree(root, path)
}

func convert(n *yaml.Node, path string) (*feature.Node, error) {
	fail := func(format string, args ...any) error {
		return &feature.Error{File: path, Line: n.Line, Msg: fmt.Sprintf(format, args...)}
	}
	switch n.Kind {
	case yaml.DocumentNode:
		if len(n.Content) != 1 {
			return nil, fail("file is empty")
		}
		return convert(n.Content[0], path)
	case yaml.AliasNode:
		return nil, fail("YAML aliases (*%s) are not allowed in a feature file", n.Value)
	case yaml.MappingNode:
		if n.Tag != "!!map" {
			return nil, fail("custom YAML tag %s is not allowed", n.Tag)
		}
		out := &feature.Node{Kind: feature.Object, Line: n.Line}
		for i := 0; i+1 < len(n.Content); i += 2 {
			k, v := n.Content[i], n.Content[i+1]
			if k.Kind != yaml.ScalarNode || k.Tag != "!!str" {
				if k.Tag == "!!merge" {
					return nil, &feature.Error{File: path, Line: k.Line, Msg: "YAML merge keys (<<) are not allowed in a feature file"}
				}
				return nil, &feature.Error{File: path, Line: k.Line, Msg: "a field name must be a string"}
			}
			child, err := convert(v, path)
			if err != nil {
				return nil, err
			}
			out.Keys = append(out.Keys, k.Value)
			out.KeyLines = append(out.KeyLines, k.Line)
			out.Values = append(out.Values, child)
		}
		return out, nil
	case yaml.SequenceNode:
		if n.Tag != "!!seq" {
			return nil, fail("custom YAML tag %s is not allowed", n.Tag)
		}
		out := &feature.Node{Kind: feature.Array, Line: n.Line}
		for _, item := range n.Content {
			child, err := convert(item, path)
			if err != nil {
				return nil, err
			}
			out.Items = append(out.Items, child)
		}
		return out, nil
	case yaml.ScalarNode:
		switch n.Tag {
		case "!!str":
			return &feature.Node{Kind: feature.String, Line: n.Line, Str: n.Value}, nil
		case "!!int", "!!float":
			return &feature.Node{Kind: feature.Other, Line: n.Line, Desc: fmt.Sprintf("the number %s (quote it to make it a string)", n.Value)}, nil
		case "!!bool":
			return &feature.Node{Kind: feature.Other, Line: n.Line, Desc: fmt.Sprintf("the boolean %s (quote it to make it a string)", n.Value)}, nil
		case "!!null":
			return &feature.Node{Kind: feature.Other, Line: n.Line, Desc: "null"}, nil
		default:
			return nil, fail("YAML tag %s is not allowed in a feature file", n.Tag)
		}
	}
	return nil, fail("unexpected YAML node")
}

var lineInError = regexp.MustCompile(`line (\d+)`)

// errorLine finds the line a YAML library error names, or 1.
func errorLine(err error) int {
	var te *yaml.TypeError
	if errors.As(err, &te) && len(te.Errors) > 0 {
		err = errors.New(te.Errors[0])
	}
	if m := lineInError.FindStringSubmatch(err.Error()); m != nil {
		if n, convErr := strconv.Atoi(m[1]); convErr == nil && n > 0 {
			return n
		}
	}
	return 1
}

var yamlPrefix = regexp.MustCompile(`^yaml: (line \d+: )?`)

func errorText(err error) string { return yamlPrefix.ReplaceAllString(err.Error(), "") }

// Render writes the canonical YAML form of a feature: two-space indent and
// fields in schema order. Its output parses back to the same feature.
func Render(f feature.Feature) []byte {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(feature.ToFile(f)); err != nil {
		panic(err) // File holds only strings and slices of them
	}
	if err := enc.Close(); err != nil {
		panic(err)
	}
	return buf.Bytes()
}
