package featuredir

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/KshitijV97/craft-rail/internal/feature"
	"github.com/KshitijV97/craft-rail/internal/verdict"
)

// guestCheckout is what every form of testdata/equivalent must parse to.
var guestCheckout = feature.Feature{
	ID:    "002-guest-checkout",
	Title: "Guest checkout",
	Criteria: []feature.Criterion{
		{ID: "AC-001", Level: verdict.Integration, Text: "Given a cart with one item, when a guest pays by card, then an order is created and a receipt email is queued."},
		{ID: "AC-002", Level: verdict.Unit, Text: `Given an invalid postcode, when the guest submits the address, then the form shows "Enter a valid postcode".`},
		{ID: "AC-003", Level: verdict.Acceptance, Text: "Given a completed guest order, when the guest opens the receipt link, then the order summary is shown."},
	},
	Links: []feature.Link{
		{Criterion: "AC-001", Check: "tests.checkout.GuestTests::test_card_payment_creates_order", Level: verdict.Integration, Dependencies: "Real database; simulated payment provider"},
		{Criterion: "AC-002", Check: "tests.checkout.AddressTests::test_postcode | rejects", Level: verdict.Unit},
	},
	Waivers: []feature.Waiver{
		{Criterion: "AC-003", Approver: "Project owner", Reason: "End-to-end suite not set up yet", Scope: "Until the Playwright suite lands"},
	},
}

func fixture(form Form) string {
	return filepath.Join("testdata", "equivalent", string(form), "002-guest-checkout")
}

// The same feature written by hand in each form gives an identical model
// (ADR-017; M1 slice 2 exit criterion).
func TestFormsAreEquivalent(t *testing.T) {
	for _, form := range Forms {
		t.Run(string(form), func(t *testing.T) {
			got, gotForm, err := Load(fixture(form))
			if err != nil {
				t.Fatal(err)
			}
			if gotForm != form {
				t.Errorf("form = %s, want %s", gotForm, form)
			}
			if !reflect.DeepEqual(got, guestCheckout) {
				t.Errorf("model differs:\n got %#v\nwant %#v", got, guestCheckout)
			}
		})
	}
}

// Converting through every form in turn and back gives the same model, and
// writing is deterministic.
func TestConvertRoundTrip(t *testing.T) {
	f := guestCheckout
	for _, form := range []Form{YAML, JSON, Markdown, JSON, YAML, Markdown} {
		dir := filepath.Join(t.TempDir(), f.ID)
		if _, err := Write(dir, f, form); err != nil {
			t.Fatalf("write %s: %v", form, err)
		}
		got, gotForm, err := Load(dir)
		if err != nil {
			t.Fatalf("load %s: %v", form, err)
		}
		if gotForm != form || !reflect.DeepEqual(got, guestCheckout) {
			t.Fatalf("after %s: form %s, model %#v", form, gotForm, got)
		}
		f = got
	}
	for _, form := range Forms {
		a, err := Render(guestCheckout, form)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := Render(guestCheckout, form)
		for name := range a {
			if !bytes.Equal(a[name], b[name]) {
				t.Errorf("%s: two renders of %s differ", form, name)
			}
		}
	}
}

// The published example converts between YAML and JSON unchanged; its
// required artifacts have no Markdown syntax yet, so Markdown refuses it.
func TestExampleFeature(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "examples", "001-account-recovery.json"))
	if err != nil {
		t.Fatal(err)
	}
	f, err := feature.ParseJSON(data, "001-account-recovery.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Criteria) != 3 || len(f.Links) != 2 || len(f.Waivers) != 1 {
		t.Fatalf("unexpected example model %#v", f)
	}
	if _, err := Render(f, YAML); err != nil {
		t.Errorf("YAML: %v", err)
	}
	if _, err := Render(f, Markdown); err == nil || !strings.Contains(err.Error(), "required artifacts") {
		t.Errorf("Markdown: err = %v, want a required-artifacts error", err)
	}
}

func TestDetect(t *testing.T) {
	links := "## Verification links\n\n| Criterion | Check | Level | Dependencies |\n|---|---|---|---|\n"
	tests := []struct {
		name    string
		files   map[string]string
		want    Form
		wantErr string
	}{
		{"yaml", map[string]string{YAMLFile: "x"}, YAML, ""},
		{"json", map[string]string{JSONFile: "x"}, JSON, ""},
		{"markdown", map[string]string{SpecFile: "# T", VerificationFile: links}, Markdown, ""},
		{"spec prose beside yaml is fine", map[string]string{YAMLFile: "x", SpecFile: "# T"}, YAML, ""},
		{"markdown not adopted", map[string]string{SpecFile: "# T", VerificationFile: "# no links heading"}, "", "no feature file"},
		{"empty folder", nil, "", "no feature file"},
		{"two forms", map[string]string{YAMLFile: "x", JSONFile: "x"}, "", "exactly one form"},
		{"three forms", map[string]string{YAMLFile: "x", JSONFile: "x", VerificationFile: links}, "", "exactly one form"},
		{"yml extension", map[string]string{"feature.yml": "x"}, "", "rename this file to feature.yaml"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			for name, body := range tt.files {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			got, err := Detect(dir)
			if tt.wantErr != "" {
				var input *feature.Error
				if !errors.As(err, &input) || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v, want an input error containing %q", err, tt.wantErr)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Fatalf("Detect = %s, %v; want %s", got, err, tt.want)
			}
		})
	}
}

func TestLoadRejectsMismatchedID(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "003-other-name")
	data, err := os.ReadFile(filepath.Join(fixture(JSON), JSONFile))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, JSONFile), data, 0o644); err != nil {
		t.Fatal(err)
	}
	_, _, err = Load(dir)
	if err == nil || !strings.Contains(err.Error(), `does not match its folder name "003-other-name"`) {
		t.Fatalf("err = %v", err)
	}
}

func TestWriteNeverOverwrites(t *testing.T) {
	t.Fatal("demonstration: this linked test fails on purpose (do not merge)")
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, SpecFile), []byte("keep me"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Write(dir, guestCheckout, YAML); err == nil {
		t.Fatal("Write into a folder with a feature file succeeded")
	}
	if _, err := os.Stat(filepath.Join(dir, YAMLFile)); err == nil {
		t.Error("feature.yaml was written despite the refusal")
	}
	if got, _ := os.ReadFile(filepath.Join(dir, SpecFile)); string(got) != "keep me" {
		t.Errorf("spec.md changed to %q", got)
	}
}

func TestParseForm(t *testing.T) {
	for in, want := range map[string]Form{"markdown": Markdown, "MD": Markdown, "yaml": YAML, "yml": YAML, "json": JSON} {
		if got, err := ParseForm(in); err != nil || got != want {
			t.Errorf("ParseForm(%q) = %s, %v", in, got, err)
		}
	}
	if _, err := ParseForm("toml"); err == nil {
		t.Error("ParseForm(toml) succeeded")
	}
}

func TestAdopted(t *testing.T) {
	for _, form := range Forms {
		if !Adopted(fixture(form)) {
			t.Errorf("%s fixture not adopted", form)
		}
	}
	dir := t.TempDir()
	if Adopted(dir) {
		t.Error("empty folder adopted")
	}
	if err := os.WriteFile(filepath.Join(dir, VerificationFile), []byte("# Old format, no links heading\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if Adopted(dir) {
		t.Error("verification.md without the links heading adopted")
	}
}
