package featuredir

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// A feature held in memory loads exactly like the same files on disk, and
// its messages use the name given.
func TestInMemoryMatchesOnDisk(t *testing.T) {
	for _, form := range Forms {
		t.Run(string(form), func(t *testing.T) {
			dir := filepath.Join("testdata", "equivalent", string(form), "002-guest-checkout")
			entries, err := os.ReadDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			files := map[string][]byte{}
			for _, e := range entries {
				data, err := os.ReadFile(filepath.Join(dir, e.Name()))
				if err != nil {
					t.Fatal(err)
				}
				files[e.Name()] = data
			}
			disk, diskForm, err := Load(dir)
			if err != nil {
				t.Fatal(err)
			}
			mem := InMemory("002-guest-checkout", "abc:specs/002-guest-checkout", files)
			if !mem.Adopted() {
				t.Fatal("not adopted")
			}
			got, gotForm, err := mem.Load()
			if err != nil || gotForm != diskForm || !reflect.DeepEqual(got, disk) {
				t.Fatalf("in memory = %+v, %s, %v; on disk %+v, %s", got, gotForm, err, disk, diskForm)
			}
		})
	}
}

func TestInMemoryNamesFilesWithItsName(t *testing.T) {
	mem := InMemory("002-x", "abc:specs/002-x", map[string][]byte{JSONFile: []byte("{")})
	_, _, err := mem.Load()
	if err == nil || err.Error()[:len("abc:specs/002-x/feature.json:")] != "abc:specs/002-x/feature.json:" {
		t.Fatalf("err = %v", err)
	}
	if got := InMemory("002-x", "n", nil); got.Adopted() {
		t.Error("an empty folder is adopted")
	}
}

func TestMemFS(t *testing.T) {
	m := memFS{"a.md": []byte("hello")}
	info, err := fs.Stat(m, "a.md")
	if err != nil || info.Name() != "a.md" || info.Size() != 5 || info.IsDir() || info.Mode() != 0o444 || !info.ModTime().IsZero() || info.Sys() != nil {
		t.Fatalf("Stat = %+v, %v", info, err)
	}
	if data, err := fs.ReadFile(m, "a.md"); err != nil || string(data) != "hello" {
		t.Fatalf("ReadFile = %q, %v", data, err)
	}
	for _, name := range []string{"b.md", "../a.md", "."} {
		if _, err := m.Open(name); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("Open(%q) = %v, want not exist", name, err)
		}
	}
}
