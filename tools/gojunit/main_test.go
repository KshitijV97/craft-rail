package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/KshitijV97/craft-rail/internal/evidence"
	"github.com/KshitijV97/craft-rail/internal/verdict"
)

const mod = "example.com/m"

// The report gojunit writes is read back by CraftRail's own JUnit reader, so
// the check names and outcomes round-trip.
func TestConvert(t *testing.T) {
	stream := strings.Join([]string{
		`{"Action":"start","Package":"example.com/m/b"}`,
		`{"Action":"run","Package":"example.com/m/b","Test":"TestB"}`,
		`{"Action":"output","Package":"example.com/m/b","Test":"TestB","Output":"b_test.go:9: boom <&>\n"}`,
		`{"Action":"fail","Package":"example.com/m/b","Test":"TestB"}`,
		`{"Action":"run","Package":"example.com/m/a","Test":"TestA"}`,
		`{"Action":"run","Package":"example.com/m/a","Test":"TestA/sub_one"}`,
		`{"Action":"pass","Package":"example.com/m/a","Test":"TestA/sub_one"}`,
		`{"Action":"pass","Package":"example.com/m/a","Test":"TestA"}`,
		`{"Action":"skip","Package":"example.com/m/a","Test":"TestSkip"}`,
		`{"Action":"run","Package":"example.com/m","Test":"TestRoot"}`,
		`{"Action":"pass","Package":"example.com/m","Test":"TestRoot"}`,
		`{"Action":"run","Package":"example.com/m/c","Test":"TestPanics"}`,
		`{"Action":"fail","Package":"example.com/m/c"}`,
		`# example.com/m/broken`,
		`broken.go:3:1: syntax error`,
		`{"Action":"output","Package":"example.com/m/broken","Output":"FAIL\texample.com/m/broken [build failed]\n"}`,
		`{"Action":"fail","Package":"example.com/m/broken"}`,
		`{"Action":"pass","Package":"example.com/m/a"}`,
		`{"Action":"fail","Package":"example.com/m/b"}`,
	}, "\n")
	report, err := Convert(strings.NewReader(stream), mod)
	if err != nil {
		t.Fatal(err)
	}
	obs, err := evidence.ParseReport(report, "junit.xml")
	if err != nil {
		t.Fatalf("CraftRail cannot read the report: %v\n%s", err, report)
	}
	var got []string
	for _, o := range obs {
		got = append(got, o.Check+"="+string(o.Outcome))
	}
	want := []string{
		".::TestRoot=" + string(verdict.Passed),
		"a::TestA=passed",
		"a::TestA/sub_one=passed",
		"a::TestSkip=skipped",
		"b::TestB=failed",
		"broken::[package]=failed",
		"c::TestPanics=failed",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("observations:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if !bytes.Contains(report, []byte("boom &lt;&amp;&gt;")) {
		t.Error("failure output is not kept, escaped, in the report")
	}
}

// The same events in another order give the same report: go test runs
// packages in parallel, so their events interleave differently each time.
func TestConvertIsDeterministic(t *testing.T) {
	lines := []string{
		`{"Action":"pass","Package":"example.com/m/a","Test":"TestA"}`,
		`{"Action":"pass","Package":"example.com/m/b","Test":"TestB"}`,
		`{"Action":"pass","Package":"example.com/m/a","Test":"TestC"}`,
	}
	a, err := Convert(strings.NewReader(strings.Join(lines, "\n")), mod)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Convert(strings.NewReader(lines[2]+"\n"+lines[1]+"\n"+lines[0]), mod)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) {
		t.Errorf("reports differ:\n%s\n%s", a, b)
	}
}

func TestConvertRejectsGarbledEvents(t *testing.T) {
	if _, err := Convert(strings.NewReader(`{"Action":`), mod); err == nil || !strings.Contains(err.Error(), "line 1") {
		t.Errorf("err = %v", err)
	}
}

func TestModulePath(t *testing.T) {
	got, err := modulePathFrom(filepath.Join("..", "..", "go.mod"))
	if err != nil || got != "github.com/KshitijV97/craft-rail" {
		t.Errorf("modulePathFrom = %q, %v", got, err)
	}
}
