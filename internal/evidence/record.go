package evidence

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// A run record says that "craftrail run" watched a report being produced at a
// commit (ADR-028). It is an empty file in the worktree's git directory,
//
//	<git dir>/craftrail/runs/<commit>/<SHA-256 of the report's bytes>
//
// so the pair in its path is all it holds: no time, report path or outcome.
// Records are never committed and never show in git status. They catch
// leftover reports, not forgery: only CI's verdict gates a merge (ADR-020).

// commitName matches a full commit SHA, in either of git's object formats.
var commitName = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})$`)

// Hash returns the hex SHA-256 of a report's bytes, which names its record.
func Hash(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// recordsDir is where the records of repo's worktree live. It need not exist.
func recordsDir(repo string) (string, error) {
	r, err := runGit(repo, "rev-parse", "--absolute-git-dir")
	if err != nil {
		return "", err
	}
	dir := strings.TrimRight(string(r.stdout), "\r\n")
	if r.code != 0 || dir == "" {
		return "", gitFail("cannot find the git directory of "+repo, r)
	}
	return filepath.Join(filepath.FromSlash(dir), "craftrail", "runs"), nil
}

// Recorded reports, for each hash, whether a record pairs it with commit. It
// writes nothing.
func Recorded(repo, commit string, hashes []string) ([]bool, error) {
	found := make([]bool, len(hashes))
	if len(hashes) == 0 {
		return found, nil
	}
	dir, err := recordsDir(repo)
	if err != nil {
		return nil, err
	}
	for i, hash := range hashes {
		info, err := os.Lstat(filepath.Join(dir, commit, hash))
		switch {
		case err == nil:
			found[i] = info.Mode().IsRegular()
		case !errors.Is(err, fs.ErrNotExist):
			return nil, gitErrorf("cannot read run records: %v", err)
		}
	}
	return found, nil
}

// Record writes a record pairing commit with each hash, and removes the
// records of every other commit.
func Record(repo, commit string, hashes []string) error {
	dir, err := recordsDir(repo)
	if err != nil {
		return err
	}
	at := filepath.Join(dir, commit)
	if err := os.MkdirAll(at, 0o755); err != nil {
		return gitErrorf("cannot write run records: %v", err)
	}
	for _, hash := range hashes {
		if err := os.WriteFile(filepath.Join(at, hash), nil, 0o644); err != nil {
			return gitErrorf("cannot write run records: %v", err)
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return gitErrorf("cannot read run records: %v", err)
	}
	for _, e := range entries {
		if e.Name() == commit || !e.IsDir() || !commitName.MatchString(e.Name()) {
			continue
		}
		if err := os.RemoveAll(filepath.Join(dir, e.Name())); err != nil {
			return gitErrorf("cannot remove old run records: %v", err)
		}
	}
	return nil
}
