package feature

import (
	"slices"

	"github.com/KshitijV97/craft-rail/internal/verdict"
)

// NodeKind is the kind of a value in a structured (YAML or JSON) document.
type NodeKind int

// Kinds of Node. Other covers numbers, booleans and null, which the format
// never accepts; Desc names which one it was.
const (
	Object NodeKind = iota
	Array
	String
	Other
)

// Node is one value of a parsed YAML or JSON document with the line it starts
// on. The JSON parser here and the YAML parser in yamlform both produce Nodes,
// so one mapping turns either into a Feature with the same rules and messages.
type Node struct {
	Kind NodeKind
	Line int
	// Str is the value of a String.
	Str string
	// Keys and Values are an Object's members in document order; Keys may
	// repeat, which FromTree rejects.
	Keys   []string
	Values []*Node
	// KeyLines are the lines of an Object's keys.
	KeyLines []int
	// Items are an Array's elements.
	Items []*Node
	// Desc names an Other value: "a number", "true", "null" and so on.
	Desc string
}

// FromTree maps a parsed YAML or JSON document onto a Feature and validates
// it. The document must match schema/feature.schema.json: unknown fields,
// missing required fields and values of the wrong type are errors.
func FromTree(root *Node, path string) (Feature, error) {
	t := treeReader{path: path}
	f, pos, err := t.feature(root)
	if err != nil {
		return Feature{}, err
	}
	normalize(&f)
	if err := validate(f, pos); err != nil {
		return Feature{}, err
	}
	return f, nil
}

// Required and optional fields of each object, as in
// schema/feature.schema.json; a test keeps them in step.
var (
	topFields       = fieldSet{required: []string{"schemaVersion", "feature", "criteria"}, optional: []string{"links", "waivers"}}
	featureFields   = fieldSet{required: []string{"id", "title"}}
	criterionFields = fieldSet{required: []string{"id", "level", "text"}, optional: []string{"requiredArtifacts"}}
	linkFields      = fieldSet{required: []string{"criterion", "check", "level"}, optional: []string{"dependencies"}}
	waiverFields    = fieldSet{required: []string{"criterion", "approver", "reason", "scope"}}
)

type fieldSet struct{ required, optional []string }

type treeReader struct{ path string }

func (t treeReader) at(line int) Pos { return Pos{File: t.path, Line: line} }

// fields checks an object's keys and returns its members by name.
func (t treeReader) fields(n *Node, what string, set fieldSet) (map[string]*Node, error) {
	required, optional := set.required, set.optional
	if n.Kind != Object {
		return nil, errorf(t.at(n.Line), "%s must be an object, not %s", what, describe(n))
	}
	out := map[string]*Node{}
	firstLine := map[string]int{}
	for i, k := range n.Keys {
		if !slices.Contains(required, k) && !slices.Contains(optional, k) {
			allowed := append(append([]string{}, required...), optional...)
			return nil, errorf(t.at(n.KeyLines[i]), "unknown field %q in %s; allowed: %s", k, what, joinQuoted(allowed))
		}
		if _, dup := out[k]; dup {
			return nil, errorf(t.at(n.KeyLines[i]), "duplicate field %q in %s (first on line %d)", k, what, firstLine[k])
		}
		out[k] = n.Values[i]
		firstLine[k] = n.KeyLines[i]
	}
	for _, k := range required {
		if _, ok := out[k]; !ok {
			return nil, errorf(t.at(n.Line), "%s is missing required field %q", what, k)
		}
	}
	return out, nil
}

func (t treeReader) str(n *Node, what string) (string, error) {
	if n.Kind != String {
		return "", errorf(t.at(n.Line), "%s must be a string, not %s", what, describe(n))
	}
	return n.Str, nil
}

func (t treeReader) array(n *Node, what string) ([]*Node, error) {
	if n.Kind != Array {
		return nil, errorf(t.at(n.Line), "%s must be a list, not %s", what, describe(n))
	}
	return n.Items, nil
}

func (t treeReader) feature(root *Node) (Feature, positions, error) {
	var f Feature
	var pos positions
	top, err := t.fields(root, "the feature file", topFields)
	if err != nil {
		return f, pos, err
	}
	version, err := t.str(top["schemaVersion"], "schemaVersion")
	if err != nil {
		return f, pos, err
	}
	if version != SchemaVersion {
		return f, pos, errorf(t.at(top["schemaVersion"].Line), "schemaVersion is %q; this version of craftrail reads %q", version, SchemaVersion)
	}

	meta, err := t.fields(top["feature"], "feature", featureFields)
	if err != nil {
		return f, pos, err
	}
	if f.ID, err = t.str(meta["id"], "feature id"); err != nil {
		return f, pos, err
	}
	if f.Title, err = t.str(meta["title"], "feature title"); err != nil {
		return f, pos, err
	}
	pos.ID, pos.Title = t.at(meta["id"].Line), t.at(meta["title"].Line)

	items, err := t.array(top["criteria"], "criteria")
	if err != nil {
		return f, pos, err
	}
	for _, item := range items {
		c, err := t.criterion(item)
		if err != nil {
			return f, pos, err
		}
		f.Criteria = append(f.Criteria, c)
		pos.Criteria = append(pos.Criteria, t.at(item.Line))
	}
	if len(items) == 0 {
		return f, pos, errorf(t.at(top["criteria"].Line), "criteria must list at least one criterion")
	}

	if n, ok := top["links"]; ok {
		if items, err = t.array(n, "links"); err != nil {
			return f, pos, err
		}
		for _, item := range items {
			l, err := t.link(item)
			if err != nil {
				return f, pos, err
			}
			f.Links = append(f.Links, l)
			pos.Links = append(pos.Links, t.at(item.Line))
		}
	}
	if n, ok := top["waivers"]; ok {
		if items, err = t.array(n, "waivers"); err != nil {
			return f, pos, err
		}
		for _, item := range items {
			w, err := t.waiver(item)
			if err != nil {
				return f, pos, err
			}
			f.Waivers = append(f.Waivers, w)
			pos.Waivers = append(pos.Waivers, t.at(item.Line))
		}
	}
	return f, pos, nil
}

func (t treeReader) criterion(n *Node) (Criterion, error) {
	var c Criterion
	m, err := t.fields(n, "a criterion", criterionFields)
	if err != nil {
		return c, err
	}
	if c.ID, err = t.str(m["id"], "criterion id"); err != nil {
		return c, err
	}
	level, err := t.str(m["level"], "criterion level")
	if err != nil {
		return c, err
	}
	c.Level = verdict.Level(level)
	if c.Text, err = t.str(m["text"], "criterion text"); err != nil {
		return c, err
	}
	if a, ok := m["requiredArtifacts"]; ok {
		items, err := t.array(a, "requiredArtifacts")
		if err != nil {
			return c, err
		}
		for _, item := range items {
			s, err := t.str(item, "a required artifact")
			if err != nil {
				return c, err
			}
			c.RequiredArtifacts = append(c.RequiredArtifacts, s)
		}
	}
	return c, nil
}

func (t treeReader) link(n *Node) (Link, error) {
	var l Link
	m, err := t.fields(n, "a link", linkFields)
	if err != nil {
		return l, err
	}
	if l.Criterion, err = t.str(m["criterion"], "link criterion"); err != nil {
		return l, err
	}
	if l.Check, err = t.str(m["check"], "link check"); err != nil {
		return l, err
	}
	level, err := t.str(m["level"], "link level")
	if err != nil {
		return l, err
	}
	l.Level = verdict.Level(level)
	if d, ok := m["dependencies"]; ok {
		if l.Dependencies, err = t.str(d, "link dependencies"); err != nil {
			return l, err
		}
	}
	return l, nil
}

func (t treeReader) waiver(n *Node) (Waiver, error) {
	var w Waiver
	m, err := t.fields(n, "a waiver", waiverFields)
	if err != nil {
		return w, err
	}
	for _, field := range []struct {
		key string
		dst *string
	}{{"criterion", &w.Criterion}, {"approver", &w.Approver}, {"reason", &w.Reason}, {"scope", &w.Scope}} {
		if *field.dst, err = t.str(m[field.key], "waiver "+field.key); err != nil {
			return w, err
		}
	}
	return w, nil
}

func describe(n *Node) string {
	switch n.Kind {
	case Object:
		return "an object"
	case Array:
		return "a list"
	case String:
		return "a string"
	default:
		return n.Desc
	}
}

func joinQuoted(names []string) string {
	out := ""
	for i, n := range names {
		if i > 0 {
			out += ", "
		}
		out += `"` + n + `"`
	}
	return out
}
