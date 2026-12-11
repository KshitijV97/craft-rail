package status

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/KshitijV97/craft-rail/internal/feature"
	"github.com/KshitijV97/craft-rail/internal/gitrepo"
)

// M2 slice 2: the features on the base branch are read from git at the merge
// base of the base ref and HEAD, with nothing checked out or written.

func loadBase(t *testing.T, repo, ref string) Base {
	t.Helper()
	b, err := LoadBase(repo, ref)
	if err != nil {
		t.Fatalf("LoadBase(%q): %v", ref, err)
	}
	return b
}

func wantGitError(t *testing.T, err error, fragment string) {
	t.Helper()
	var ge *gitrepo.Error
	if !errors.As(err, &ge) || !strings.Contains(err.Error(), fragment) {
		t.Fatalf("err = %v, want a git error containing %q", err, fragment)
	}
}

// The same feature read from the working tree and from a commit gives an
// identical model, in every form (slice 2's done-when).
func TestBaseMatchesTheTree(t *testing.T) {
	for _, form := range []string{"markdown", "yaml", "json"} {
		t.Run(form, func(t *testing.T) {
			repo, _ := newRepo(t, form)
			tree, _, _, err := Discover(repo)
			if err != nil {
				t.Fatal(err)
			}
			b := loadBase(t, repo, "HEAD")
			if want := gitT(t, repo, "rev-parse", "HEAD"); b.Commit != want || b.Ref != "HEAD" {
				t.Errorf("Commit, Ref = %q, %q; want %q, HEAD", b.Commit, b.Ref, want)
			}
			if len(b.Features) != 1 || !reflect.DeepEqual(b.Features, tree) {
				t.Errorf("base features differ from the tree:\nbase %+v\ntree %+v", b.Features, tree)
			}
		})
	}
}

// branchRepo returns a repository whose main branch has moved on after
// feature was branched from it, with feature checked out. Both sides edit the
// feature's verification file, so each side's content is recognisable.
func branchRepo(t *testing.T) (repo, forkPoint string) {
	t.Helper()
	repo, _ = newRepo(t, "markdown")
	gitT(t, repo, "branch", "-M", "main")
	forkPoint = gitT(t, repo, "rev-parse", "HEAD")
	ver := filepath.Join(repo, "specs", "002-guest-checkout", "verification.md")
	original, err := os.ReadFile(ver)
	if err != nil {
		t.Fatal(err)
	}
	gitT(t, repo, "switch", "-q", "-c", "feature")
	write(t, ver, string(original)+"\nBranch notes.\n")
	gitT(t, repo, "commit", "-q", "-am", "branch")
	gitT(t, repo, "switch", "-q", "main")
	write(t, filepath.Join(repo, "specs", "003-later", "feature.json"), "not even json")
	gitT(t, repo, "add", "-A")
	gitT(t, repo, "commit", "-q", "-m", "main moves on")
	gitT(t, repo, "switch", "-q", "feature")
	return repo, forkPoint
}

// Comparing with the merge base shows only what the branch changes: a
// feature added to main after the branch was cut is not part of its base.
func TestBaseIsTheMergeBase(t *testing.T) {
	repo, forkPoint := branchRepo(t)
	b := loadBase(t, repo, "main")
	if b.Commit != forkPoint {
		t.Errorf("Commit = %s, want the fork point %s", b.Commit, forkPoint)
	}
	if len(b.Features) != 1 || b.Features[0].ID != "002-guest-checkout" {
		t.Errorf("features = %+v, want only 002-guest-checkout as at the fork point", b.Features)
	}
}

func TestBaseReadsTheCommitNotTheWorkingTree(t *testing.T) {
	repo, _ := newRepo(t, "yaml")
	committed := loadBase(t, repo, "HEAD")
	write(t, filepath.Join(repo, "specs", "002-guest-checkout", "feature.yaml"), "broken: [")
	write(t, filepath.Join(repo, "specs", "004-untracked", "feature.json"), "{")
	if got := loadBase(t, repo, "HEAD"); !reflect.DeepEqual(got, committed) {
		t.Errorf("uncommitted edits changed the base:\n got %+v\nwant %+v", got, committed)
	}
}

func TestBaseWithoutSpecsHasNoFeatures(t *testing.T) {
	repo, _ := newRepo(t, "json")
	gitT(t, repo, "rm", "-q", "-r", "specs")
	gitT(t, repo, "commit", "-q", "-m", "drop specs")
	if b := loadBase(t, repo, "HEAD"); len(b.Features) != 0 {
		t.Errorf("features = %+v, want none", b.Features)
	}
}

// Folders without a feature file, files outside a feature folder's top level
// and folders not named like a feature are skipped, as on the working tree.
func TestBaseSkipsWhatDiscoverySkips(t *testing.T) {
	repo, _ := newRepo(t, "json")
	write(t, filepath.Join(repo, "specs", "005-notes", "spec.md"), "# Notes\n")
	write(t, filepath.Join(repo, "specs", "002-guest-checkout", "old", "feature.json"), "{")
	write(t, filepath.Join(repo, "specs", "drafts", "feature.json"), "{")
	write(t, filepath.Join(repo, "specs", "spec.md"), "stray\n")
	gitT(t, repo, "add", "-A")
	gitT(t, repo, "commit", "-q", "-m", "extras")
	b := loadBase(t, repo, "HEAD")
	if len(b.Features) != 1 || b.Features[0].ID != "002-guest-checkout" {
		t.Errorf("features = %+v, want only 002-guest-checkout", b.Features)
	}
}

// A malformed feature file on the base is invalid input, named as
// SHA:specs/folder/file with its line, so it is clear the base is at fault.
func TestMalformedBaseFileNamesTheCommit(t *testing.T) {
	repo, _ := newRepo(t, "json")
	path := filepath.Join(repo, "specs", "002-guest-checkout", "feature.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	write(t, path, strings.Replace(string(data), "craftrail.feature/1", "craftrail.feature/9", 1))
	gitT(t, repo, "commit", "-q", "-am", "break it")
	sha := gitT(t, repo, "rev-parse", "HEAD")
	_, err = LoadBase(repo, "HEAD")
	var fe *feature.Error
	if !errors.As(err, &fe) {
		t.Fatalf("err = %v, want a feature error", err)
	}
	if want := sha[:12] + ":specs/002-guest-checkout/feature.json"; fe.File != want || fe.Line != 2 {
		t.Errorf("error at %s:%d, want %s:2", fe.File, fe.Line, want)
	}
}

func TestBaseFolderWithTwoFormsIsAnError(t *testing.T) {
	repo, _ := newRepo(t, "json")
	copyDir(t, filepath.Join(equivalent, "yaml", "002-guest-checkout"), filepath.Join(repo, "specs", "002-guest-checkout"))
	gitT(t, repo, "add", "-A")
	gitT(t, repo, "commit", "-q", "-m", "two forms")
	_, err := LoadBase(repo, "HEAD")
	if err == nil || !strings.Contains(err.Error(), ":specs/002-guest-checkout:1: a feature uses exactly one form") {
		t.Fatalf("err = %v", err)
	}
}

func TestBaseSymlinkedFeatureFileIsAnError(t *testing.T) {
	repo, _ := newRepo(t, "json")
	folder := filepath.Join(repo, "specs", "006-linked")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join("..", "002-guest-checkout", "feature.json"), filepath.Join(folder, "feature.json")); err != nil {
		t.Skipf("cannot create a symbolic link here: %v", err)
	}
	gitT(t, repo, "add", "-A")
	gitT(t, repo, "commit", "-q", "-m", "link")
	_, err := LoadBase(repo, "HEAD")
	wantGitError(t, err, "specs/006-linked/feature.json is a symbolic link")
}

func TestBaseErrors(t *testing.T) {
	t.Run("unknown ref says to fetch it", func(t *testing.T) {
		repo, _ := newRepo(t, "json")
		_, err := LoadBase(repo, "origin/main")
		wantGitError(t, err, "fetch it first")
	})
	t.Run("a ref that looks like an option is refused", func(t *testing.T) {
		repo, _ := newRepo(t, "json")
		_, err := LoadBase(repo, "--output=x")
		wantGitError(t, err, "invalid revision")
	})
	t.Run("not a git repository", func(t *testing.T) {
		requireGit(t)
		_, err := LoadBase(t.TempDir(), "main")
		wantGitError(t, err, "not a git repository")
	})
	t.Run("a shallow clone says to fetch the full history", func(t *testing.T) {
		origin, _ := branchRepo(t)
		gitT(t, origin, "switch", "-q", "main")
		clone := filepath.Join(t.TempDir(), "clone")
		slash := filepath.ToSlash(origin)
		if !strings.HasPrefix(slash, "/") {
			slash = "/" + slash
		}
		gitT(t, filepath.Dir(clone), "clone", "-q", "--depth", "1", "--no-single-branch", "file://"+slash, clone)
		gitT(t, clone, "switch", "-q", "feature")
		_, err := LoadBase(clone, "origin/main")
		wantGitError(t, err, "shallow clone")
	})
}

func TestUnrelatedHistoriesHaveNoMergeBase(t *testing.T) {
	repo, _ := newRepo(t, "json")
	gitT(t, repo, "branch", "-M", "main")
	gitT(t, repo, "switch", "-q", "--orphan", "other")
	write(t, filepath.Join(repo, "x.txt"), "x\n")
	gitT(t, repo, "add", "x.txt")
	gitT(t, repo, "commit", "-q", "-m", "orphan")
	_, err := LoadBase(repo, "main")
	wantGitError(t, err, "have no common ancestor")
}

func TestLoadBaseLeavesTheRepositoryUnchanged(t *testing.T) {
	repo, _ := branchRepo(t)
	write(t, filepath.Join(repo, "README.md"), "edited\n")
	before := snapshot(t, repo)
	loadBase(t, repo, "main")
	if _, err := LoadBase(repo, "missing"); err == nil {
		t.Fatal("LoadBase with a missing ref succeeded")
	}
	if after := snapshot(t, repo); !reflect.DeepEqual(before, after) {
		t.Error("the repository changed while reading the base")
	}
}
