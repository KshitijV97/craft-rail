package feature

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
)

// ParseJSON parses the JSON form of a feature. path labels error messages.
func ParseJSON(data []byte, path string) (Feature, error) {
	text, err := decodeText(data, path)
	if err != nil {
		return Feature{}, err
	}
	root, err := jsonTree([]byte(text), path)
	if err != nil {
		return Feature{}, err
	}
	return FromTree(root, path)
}

// jsonTree reads a JSON document into Nodes, keeping each value's line and
// every object key, including repeated ones, which encoding/json would merge.
func jsonTree(data []byte, path string) (*Node, error) {
	r := &jsonReader{data: data, path: path, dec: json.NewDecoder(bytes.NewReader(data))}
	r.dec.UseNumber()
	root, err := r.value()
	if err != nil {
		return nil, err
	}
	if _, err := r.dec.Token(); err != io.EOF {
		return nil, errorf(r.at(), "unexpected content after the JSON document")
	}
	return root, nil
}

type jsonReader struct {
	data []byte
	path string
	dec  *json.Decoder
}

// at is the position of the token just read.
func (r *jsonReader) at() Pos {
	off := int(r.dec.InputOffset())
	if off > len(r.data) {
		off = len(r.data)
	}
	if off > 0 {
		off-- // the offset is just past the token
	}
	return Pos{File: r.path, Line: 1 + bytes.Count(r.data[:off], []byte("\n"))}
}

func (r *jsonReader) token() (json.Token, Pos, error) {
	tok, err := r.dec.Token()
	if err != nil {
		var syntax *json.SyntaxError
		if errors.As(err, &syntax) {
			off := int(syntax.Offset)
			if off > len(r.data) {
				off = len(r.data)
			}
			line := 1 + bytes.Count(r.data[:off], []byte("\n"))
			return nil, Pos{}, errorf(Pos{File: r.path, Line: line}, "invalid JSON: %v", syntax)
		}
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			// The decoder's offset at end of input differs between Go
			// versions; the end of the file is its last line either way.
			last := Pos{File: r.path, Line: 1 + bytes.Count(r.data, []byte("\n"))}
			return nil, Pos{}, errorf(last, "invalid JSON: unexpected end of file")
		}
		return nil, Pos{}, errorf(r.at(), "invalid JSON: %v", err)
	}
	return tok, r.at(), nil
}

func (r *jsonReader) value() (*Node, error) {
	tok, pos, err := r.token()
	if err != nil {
		return nil, err
	}
	return r.valueFrom(tok, pos)
}

func (r *jsonReader) valueFrom(tok json.Token, pos Pos) (*Node, error) {
	switch v := tok.(type) {
	case json.Delim:
		switch v {
		case '{':
			n := &Node{Kind: Object, Line: pos.Line}
			for r.dec.More() {
				keyTok, keyPos, err := r.token()
				if err != nil {
					return nil, err
				}
				key, _ := keyTok.(string)
				child, err := r.value()
				if err != nil {
					return nil, err
				}
				n.Keys = append(n.Keys, key)
				n.KeyLines = append(n.KeyLines, keyPos.Line)
				n.Values = append(n.Values, child)
			}
			if _, _, err := r.token(); err != nil { // '}'
				return nil, err
			}
			return n, nil
		case '[':
			n := &Node{Kind: Array, Line: pos.Line}
			for r.dec.More() {
				child, err := r.value()
				if err != nil {
					return nil, err
				}
				n.Items = append(n.Items, child)
			}
			if _, _, err := r.token(); err != nil { // ']'
				return nil, err
			}
			return n, nil
		}
	case string:
		return &Node{Kind: String, Line: pos.Line, Str: v}, nil
	case json.Number:
		return &Node{Kind: Other, Line: pos.Line, Desc: "a number"}, nil
	case bool:
		if v {
			return &Node{Kind: Other, Line: pos.Line, Desc: "true"}, nil
		}
		return &Node{Kind: Other, Line: pos.Line, Desc: "false"}, nil
	case nil:
		return &Node{Kind: Other, Line: pos.Line, Desc: "null"}, nil
	}
	return nil, errorf(pos, "invalid JSON: unexpected %v", tok)
}

// File is the YAML and JSON shape of a feature, field for field as in
// schema/feature.schema.json. The JSON and YAML writers use it so both forms
// list fields in the schema's order.
type File struct {
	SchemaVersion string     `json:"schemaVersion" yaml:"schemaVersion"`
	Feature       FileMeta   `json:"feature" yaml:"feature"`
	Criteria      []FileCrit `json:"criteria" yaml:"criteria"`
	Links         []FileLink `json:"links,omitempty" yaml:"links,omitempty"`
	Waivers       []FileWaiv `json:"waivers,omitempty" yaml:"waivers,omitempty"`
}

// FileMeta is the "feature" object of a File.
type FileMeta struct {
	ID    string `json:"id" yaml:"id"`
	Title string `json:"title" yaml:"title"`
}

// FileCrit is one criterion of a File.
type FileCrit struct {
	ID                string   `json:"id" yaml:"id"`
	Level             string   `json:"level" yaml:"level"`
	Text              string   `json:"text" yaml:"text"`
	RequiredArtifacts []string `json:"requiredArtifacts,omitempty" yaml:"requiredArtifacts,omitempty"`
}

// FileLink is one link of a File.
type FileLink struct {
	Criterion    string `json:"criterion" yaml:"criterion"`
	Check        string `json:"check" yaml:"check"`
	Level        string `json:"level" yaml:"level"`
	Dependencies string `json:"dependencies,omitempty" yaml:"dependencies,omitempty"`
}

// FileWaiv is one waiver of a File.
type FileWaiv struct {
	Criterion string `json:"criterion" yaml:"criterion"`
	Approver  string `json:"approver" yaml:"approver"`
	Reason    string `json:"reason" yaml:"reason"`
	Scope     string `json:"scope" yaml:"scope"`
}

// ToFile converts a Feature to its YAML and JSON shape.
func ToFile(f Feature) File {
	out := File{SchemaVersion: SchemaVersion, Feature: FileMeta{ID: f.ID, Title: f.Title}}
	for _, c := range f.Criteria {
		out.Criteria = append(out.Criteria, FileCrit{ID: c.ID, Level: string(c.Level), Text: c.Text, RequiredArtifacts: c.RequiredArtifacts})
	}
	for _, l := range f.Links {
		out.Links = append(out.Links, FileLink{Criterion: l.Criterion, Check: l.Check, Level: string(l.Level), Dependencies: l.Dependencies})
	}
	for _, w := range f.Waivers {
		out.Waivers = append(out.Waivers, FileWaiv(w))
	}
	return out
}

// RenderJSON writes the canonical JSON form of a feature: two-space indent,
// fields in schema order, no HTML escaping, and a final newline.
func RenderJSON(f Feature) []byte {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(ToFile(f)); err != nil {
		panic(err) // File holds only strings and slices of them
	}
	return buf.Bytes()
}
