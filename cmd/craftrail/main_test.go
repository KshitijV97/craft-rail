package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStdout string
		wantStderr string
	}{
		{"version flag", []string{"--version"}, exitOK, "craftrail ", ""},
		{"version command", []string{"version"}, exitOK, "craftrail ", ""},
		{"help flag", []string{"--help"}, exitOK, "Usage:", ""},
		{"short help flag", []string{"-h"}, exitOK, "Usage:", ""},
		{"no arguments", nil, exitInvalidInput, "", "Usage:"},
		{"unknown command", []string{"frobnicate"}, exitInvalidInput, "", `unknown command "frobnicate"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tt.args, &stdout, &stderr)
			if code != tt.wantCode {
				t.Errorf("exit code = %d, want %d", code, tt.wantCode)
			}
			if !strings.Contains(stdout.String(), tt.wantStdout) {
				t.Errorf("stdout = %q, want it to contain %q", stdout.String(), tt.wantStdout)
			}
			if tt.wantStdout == "" && stdout.Len() != 0 {
				t.Errorf("stdout = %q, want empty", stdout.String())
			}
			if !strings.Contains(stderr.String(), tt.wantStderr) {
				t.Errorf("stderr = %q, want it to contain %q", stderr.String(), tt.wantStderr)
			}
			if tt.wantStderr == "" && stderr.Len() != 0 {
				t.Errorf("stderr = %q, want empty", stderr.String())
			}
		})
	}
}

func TestResolveVersionPrefersStampedVersion(t *testing.T) {
	old := version
	t.Cleanup(func() { version = old })

	version = "v1.2.3"
	if got := resolveVersion(); got != "v1.2.3" {
		t.Errorf("resolveVersion() = %q, want %q", got, "v1.2.3")
	}
}

func TestResolveVersionFallsBackWhenUnstamped(t *testing.T) {
	old := version
	t.Cleanup(func() { version = old })

	version = ""
	if got := resolveVersion(); got == "" {
		t.Error("resolveVersion() returned an empty string")
	}
}

func TestConvert(t *testing.T) {
	fixtures := filepath.Join("..", "..", "internal", "featuredir", "testdata", "equivalent")
	md := filepath.Join(fixtures, "markdown", "002-guest-checkout")
	yamlDir := filepath.Join(fixtures, "yaml", "002-guest-checkout")

	t.Run("markdown to json on stdout", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		if code := run([]string{"convert", "--to", "json", md}, &stdout, &stderr); code != exitOK {
			t.Fatalf("exit %d: %s", code, stderr.String())
		}
		if !strings.HasPrefix(stdout.String(), "{\n  \"schemaVersion\": \"craftrail.feature/1\",") {
			t.Errorf("stdout = %q", stdout.String())
		}
	})

	t.Run("yaml to markdown in a folder, deterministic", func(t *testing.T) {
		var outputs []string
		for i := 0; i < 2; i++ {
			out := filepath.Join(t.TempDir(), "002-guest-checkout")
			var stdout, stderr bytes.Buffer
			if code := run([]string{"convert", "--to=markdown", "--out", out, yamlDir}, &stdout, &stderr); code != exitOK {
				t.Fatalf("exit %d: %s", code, stderr.String())
			}
			spec, err := os.ReadFile(filepath.Join(out, "spec.md"))
			if err != nil {
				t.Fatal(err)
			}
			ver, err := os.ReadFile(filepath.Join(out, "verification.md"))
			if err != nil {
				t.Fatal(err)
			}
			outputs = append(outputs, string(spec)+string(ver))
			if !strings.Contains(stdout.String(), "wrote ") {
				t.Errorf("stdout = %q", stdout.String())
			}
		}
		if outputs[0] != outputs[1] {
			t.Error("two conversions differ")
		}
	})

	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStderr string
	}{
		{"help", []string{"convert", "-h"}, exitOK, "Usage:"},
		{"no form", []string{"convert", md}, exitInvalidInput, "Usage:"},
		{"no folder", []string{"convert", "--to", "yaml"}, exitInvalidInput, "Usage:"},
		{"unknown form", []string{"convert", "--to", "toml", md}, exitInvalidInput, `unknown form "toml"`},
		{"markdown needs out", []string{"convert", "--to", "markdown", yamlDir}, exitInvalidInput, "give a folder with --out"},
		{"no feature", []string{"convert", "--to", "yaml", t.TempDir()}, exitInvalidInput, "no feature file"},
		{"refuses to overwrite", []string{"convert", "--to", "json", "--out", md, yamlDir}, exitInvalidInput, "already exists"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run(tt.args, &stdout, &stderr); code != tt.wantCode {
				t.Errorf("exit code = %d, want %d", code, tt.wantCode)
			}
			if !strings.Contains(stderr.String(), tt.wantStderr) {
				t.Errorf("stderr = %q, want it to contain %q", stderr.String(), tt.wantStderr)
			}
		})
	}

	t.Run("input error names file and line", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "005-broken")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		doc := "schemaVersion: craftrail.feature/1\nfeature: {id: 005-broken, title: T}\ncriteria:\n  - {id: AC-001, level: e2e, text: x}\n"
		if err := os.WriteFile(filepath.Join(dir, "feature.yaml"), []byte(doc), 0o644); err != nil {
			t.Fatal(err)
		}
		var stdout, stderr bytes.Buffer
		if code := run([]string{"convert", "--to", "json", dir}, &stdout, &stderr); code != exitInvalidInput {
			t.Fatalf("exit %d", code)
		}
		want := "craftrail: " + filepath.Join(dir, "feature.yaml") + `:4: unknown level "e2e"`
		if !strings.HasPrefix(stderr.String(), want) {
			t.Errorf("stderr = %q, want prefix %q", stderr.String(), want)
		}
	})
}
