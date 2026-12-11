package feature

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/KshitijV97/craft-rail/internal/verdict"
)

// The Markdown form (ADR-015) is two files in the feature folder: spec.md
// holds the title (its first level-1 heading) and one bullet per criterion,
//
//	- `AC-001` (required level: `unit`) Given ..., when ..., then ...
//
// whose text may continue on following indented lines; verification.md holds
// a links table under "## Verification links" and an optional waivers table
// under "## Waivers". The grammar is strict: anything that looks like a
// criterion or table row but does not parse is an error with file and line.
// Fenced code blocks are ignored.

// Table headings and columns of verification.md.
const (
	LinksHeading   = "Verification links"
	WaiversHeading = "Waivers"
)

var (
	linkColumns   = []string{"Criterion", "Check", "Level", "Dependencies"}
	waiverColumns = []string{"Criterion", "Approver", "Reason", "Scope"}

	bulletStart     = regexp.MustCompile("^\\s*[-*+]\\s+`(AC-[^`]*)`")
	criterionBullet = regexp.MustCompile("^\\s*[-*+]\\s+`(AC-[^`]*)`\\s*\\(required level:\\s*`([^`]*)`\\)(.*)$")
	anyBullet       = regexp.MustCompile(`^\s*([-*+]|[0-9]+[.)])\s`)
	fenceLine       = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})")
	headingLine     = regexp.MustCompile(`^ {0,3}(#{1,6})\s+(.*?)\s*#*\s*$`)
	separatorCell   = regexp.MustCompile(`^:?-+:?$`)
)

type numbered struct {
	n    int
	text string
}

// lines splits text into lines outside fenced code blocks, numbered from 1.
func lines(text string) []numbered {
	text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
	var out []numbered
	fence := ""
	for i, line := range strings.Split(text, "\n") {
		m := fenceLine.FindStringSubmatch(line)
		switch {
		case fence == "" && m != nil:
			fence = m[1]
		case fence == "":
			out = append(out, numbered{i + 1, line})
		case m != nil && m[1][0] == fence[0] && len(m[1]) >= len(fence):
			fence = ""
		}
	}
	return out
}

func heading(line string) (level int, name string, ok bool) {
	m := headingLine.FindStringSubmatch(line)
	if m == nil {
		return 0, "", false
	}
	return len(m[1]), m[2], true
}

// HasLinksHeading reports whether a verification.md text has adopted the
// format, that is, has a "## Verification links" heading outside code.
func HasLinksHeading(verification string) bool {
	for _, l := range lines(verification) {
		if lvl, name, ok := heading(l.text); ok && lvl == 2 && name == LinksHeading {
			return true
		}
	}
	return false
}

// ParseMarkdown parses the Markdown form of feature id from the texts of its
// spec.md and verification.md. The paths label error messages.
func ParseMarkdown(id string, spec []byte, specPath string, verification []byte, verificationPath string) (Feature, error) {
	specText, err := decodeText(spec, specPath)
	if err != nil {
		return Feature{}, err
	}
	verText, err := decodeText(verification, verificationPath)
	if err != nil {
		return Feature{}, err
	}
	f := Feature{ID: id}
	pos := positions{ID: Pos{File: specPath, Line: 1}}
	if err := parseSpec(specText, specPath, &f, &pos); err != nil {
		return Feature{}, err
	}
	if err := parseVerification(verText, verificationPath, &f, &pos); err != nil {
		return Feature{}, err
	}
	normalize(&f)
	if err := validate(f, pos); err != nil {
		return Feature{}, err
	}
	return f, nil
}

func parseSpec(text, path string, f *Feature, pos *positions) error {
	ls := lines(text)
	titled := false
	for i := 0; i < len(ls); i++ {
		l := ls[i]
		if lvl, name, ok := heading(l.text); ok {
			if lvl == 1 && !titled {
				f.Title, pos.Title, titled = name, Pos{File: path, Line: l.n}, true
			}
			continue
		}
		if !bulletStart.MatchString(l.text) {
			continue
		}
		m := criterionBullet.FindStringSubmatch(l.text)
		if m == nil {
			return errorf(Pos{File: path, Line: l.n}, "criterion has no required level; expected \"- `AC-001` (required level: `unit`) Given ..., when ..., then ...\"")
		}
		text := strings.TrimSpace(m[3])
		// The text continues on directly following lines that are indented,
		// not blank, and start no new list item or heading.
		for last := l.n; i+1 < len(ls); i++ {
			next := ls[i+1]
			if next.n != last+1 || strings.TrimSpace(next.text) == "" ||
				!(strings.HasPrefix(next.text, " ") || strings.HasPrefix(next.text, "\t")) ||
				anyBullet.MatchString(next.text) || headingLine.MatchString(next.text) {
				break
			}
			text += " " + strings.TrimSpace(next.text)
			last = next.n
		}
		f.Criteria = append(f.Criteria, Criterion{ID: m[1], Level: verdict.Level(m[2]), Text: text})
		pos.Criteria = append(pos.Criteria, Pos{File: path, Line: l.n})
	}
	if !titled {
		return errorf(Pos{File: path, Line: 1}, "spec.md has no level-1 heading; its first \"# \" heading is the feature title")
	}
	return nil
}

type section struct {
	line int
	body []numbered
}

func parseVerification(text, path string, f *Feature, pos *positions) error {
	sections := map[string]*section{}
	var current *section
	for _, l := range lines(text) {
		if lvl, name, ok := heading(l.text); ok {
			current = nil
			if lvl == 2 && (name == LinksHeading || name == WaiversHeading) {
				if s, dup := sections[name]; dup {
					return errorf(Pos{File: path, Line: l.n}, "duplicate \"## %s\" heading (first on line %d)", name, s.line)
				}
				current = &section{line: l.n}
				sections[name] = current
			}
			continue
		}
		if current != nil {
			current.body = append(current.body, l)
		}
	}
	links, ok := sections[LinksHeading]
	if !ok {
		return errorf(Pos{File: path, Line: 1}, "missing \"## %s\" heading", LinksHeading)
	}
	rows, err := readTable(links, LinksHeading, linkColumns, path)
	if err != nil {
		return err
	}
	for _, r := range rows {
		f.Links = append(f.Links, Link{
			Criterion:    unquote(r.cells[0]),
			Check:        unquote(r.cells[1]),
			Level:        verdict.Level(unquote(r.cells[2])),
			Dependencies: r.cells[3],
		})
		pos.Links = append(pos.Links, Pos{File: path, Line: r.n})
	}
	if waivers, ok := sections[WaiversHeading]; ok {
		rows, err := readTable(waivers, WaiversHeading, waiverColumns, path)
		if err != nil {
			return err
		}
		for _, r := range rows {
			f.Waivers = append(f.Waivers, Waiver{Criterion: unquote(r.cells[0]), Approver: r.cells[1], Reason: r.cells[2], Scope: r.cells[3]})
			pos.Waivers = append(pos.Waivers, Pos{File: path, Line: r.n})
		}
	}
	return nil
}

type row struct {
	n     int
	cells []string
}

func isRow(line string) bool { return strings.HasPrefix(strings.TrimLeft(line, " \t"), "|") }

// readTable reads the one table under a heading and returns its data rows.
func readTable(s *section, name string, columns []string, path string) ([]row, error) {
	body := s.body
	i := 0
	for i < len(body) && !isRow(body[i].text) {
		i++
	}
	if i == len(body) {
		return nil, errorf(Pos{File: path, Line: s.line}, "no table under the \"## %s\" heading", name)
	}
	header := body[i]
	if cells := splitRow(header.text); strings.Join(cells, "\x00") != strings.Join(columns, "\x00") {
		return nil, errorf(Pos{File: path, Line: header.n}, "table header must be | %s |, got %q", strings.Join(columns, " | "), strings.TrimSpace(header.text))
	}
	if i+1 == len(body) || !isRow(body[i+1].text) || body[i+1].n != header.n+1 {
		return nil, errorf(Pos{File: path, Line: header.n}, "table header is not followed by a separator row")
	}
	sep := body[i+1]
	cells := splitRow(sep.text)
	if len(cells) != len(columns) {
		return nil, errorf(Pos{File: path, Line: sep.n}, "malformed table separator row")
	}
	for _, c := range cells {
		if !separatorCell.MatchString(c) {
			return nil, errorf(Pos{File: path, Line: sep.n}, "malformed table separator row")
		}
	}
	var rows []row
	i += 2
	for i < len(body) && isRow(body[i].text) && body[i].n == body[i-1].n+1 {
		cells := splitRow(body[i].text)
		if len(cells) != len(columns) {
			return nil, errorf(Pos{File: path, Line: body[i].n}, "malformed table row: expected %d cells, got %d", len(columns), len(cells))
		}
		rows = append(rows, row{body[i].n, cells})
		i++
	}
	for ; i < len(body); i++ {
		if isRow(body[i].text) {
			return nil, errorf(Pos{File: path, Line: body[i].n}, "a second table under the \"## %s\" heading", name)
		}
	}
	return rows, nil
}

// splitRow splits a table row into trimmed cells. "\|" is a literal pipe.
func splitRow(line string) []string {
	body := strings.TrimSpace(line)[1:]
	if strings.HasSuffix(body, "|") && !strings.HasSuffix(body, `\|`) {
		body = body[:len(body)-1]
	}
	var cells []string
	var cell strings.Builder
	for i := 0; i < len(body); i++ {
		switch {
		case body[i] == '\\' && i+1 < len(body) && body[i+1] == '|':
			cell.WriteByte('|')
			i++
		case body[i] == '|':
			cells = append(cells, strings.TrimSpace(cell.String()))
			cell.Reset()
		default:
			cell.WriteByte(body[i])
		}
	}
	return append(cells, strings.TrimSpace(cell.String()))
}

// unquote strips one pair of backticks around a whole cell.
func unquote(cell string) string {
	if len(cell) >= 2 && strings.HasPrefix(cell, "`") && strings.HasSuffix(cell, "`") {
		return strings.TrimSpace(cell[1 : len(cell)-1])
	}
	return cell
}

// RenderMarkdown writes the canonical Markdown form of a feature: the texts of
// spec.md and verification.md. It fails for a feature the Markdown form
// cannot express: required artifacts (ADR-022 gives them no Markdown syntax
// yet) and values that would break a line or a backtick span.
func RenderMarkdown(f Feature) (spec, verification []byte, err error) {
	if err := singleLine("feature title", f.Title); err != nil {
		return nil, nil, err
	}
	var s strings.Builder
	fmt.Fprintf(&s, "# %s\n\n## Acceptance criteria\n\n", f.Title)
	for _, c := range f.Criteria {
		if len(c.RequiredArtifacts) > 0 {
			return nil, nil, fmt.Errorf("criterion %s lists required artifacts, which the Markdown form cannot express yet; keep this feature in YAML or JSON", c.ID)
		}
		if err := singleLine("criterion "+c.ID+" text", c.Text); err != nil {
			return nil, nil, err
		}
		fmt.Fprintf(&s, "- `%s` (required level: `%s`) %s\n", c.ID, c.Level, c.Text)
	}

	var v strings.Builder
	fmt.Fprintf(&v, "# Verification: %s\n\n## %s\n\n| %s |\n|---|---|---|---|\n", f.Title, LinksHeading, strings.Join(linkColumns, " | "))
	for _, l := range f.Links {
		check, err := code("check", l.Check)
		if err != nil {
			return nil, nil, err
		}
		deps := l.Dependencies
		if deps == "" {
			deps = "-"
		}
		if err := singleLine("dependencies", deps); err != nil {
			return nil, nil, err
		}
		fmt.Fprintf(&v, "| `%s` | %s | `%s` | %s |\n", l.Criterion, check, l.Level, cell(deps))
	}
	if len(f.Waivers) > 0 {
		fmt.Fprintf(&v, "\n## %s\n\n| %s |\n|---|---|---|---|\n", WaiversHeading, strings.Join(waiverColumns, " | "))
		for _, w := range f.Waivers {
			for _, field := range []struct{ name, value string }{{"waiver approver", w.Approver}, {"waiver reason", w.Reason}, {"waiver scope", w.Scope}} {
				if err := singleLine(field.name, field.value); err != nil {
					return nil, nil, err
				}
				if strings.HasPrefix(field.value, "`") && strings.HasSuffix(field.value, "`") {
					return nil, nil, fmt.Errorf("%s %q is wrapped in backticks, which the Markdown form would drop", field.name, field.value)
				}
			}
			fmt.Fprintf(&v, "| `%s` | %s | %s | %s |\n", w.Criterion, cell(w.Approver), cell(w.Reason), cell(w.Scope))
		}
	}
	return []byte(s.String()), []byte(v.String()), nil
}

func singleLine(what, value string) error {
	if strings.ContainsAny(value, "\r\n") {
		return fmt.Errorf("%s spans several lines, which the Markdown form cannot express", what)
	}
	return nil
}

// cell escapes a table cell's pipes.
func cell(s string) string { return strings.ReplaceAll(s, "|", `\|`) }

// code renders a value as a backtick span in a table cell.
func code(what, value string) (string, error) {
	if strings.Contains(value, "`") {
		return "", fmt.Errorf("%s %q contains a backtick, which the Markdown form cannot express", what, value)
	}
	return "`" + cell(value) + "`", nil
}
