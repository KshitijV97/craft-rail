package gitrepo

import (
	"bytes"
	"path"
	"strconv"
	"strings"
)

// env is the environment this package's own reads use. A variable so a test
// can add a ceiling directory.
var env = CleanEnv

func run(repo string, args ...string) (Result, error) { return Run(env(), repo, args...) }

// Commit resolves rev, such as a branch, tag or SHA, to the full SHA of the
// commit it names in repo.
func Commit(repo, rev string) (string, error) {
	if rev == "" || strings.HasPrefix(rev, "-") {
		return "", Errorf("invalid revision %q", rev)
	}
	r, err := run(repo, "rev-parse", "--verify", "--quiet", rev+"^{commit}")
	if err != nil {
		return "", err
	}
	if sha := strings.TrimSpace(string(r.Stdout)); r.Code == 0 && sha != "" {
		return sha, nil
	}
	if len(bytes.TrimSpace(r.Stderr)) > 0 {
		return "", Fail("cannot resolve "+rev, r)
	}
	return "", Errorf("no commit named %q in %s; fetch it first, for example: git fetch origin %s", rev, repo, rev)
}

// MergeBase returns the full SHA of the best common ancestor of commits a and
// b. In a shallow clone that lacks it, the error says to fetch the full
// history.
func MergeBase(repo, a, b string) (string, error) {
	r, err := run(repo, "merge-base", a, b)
	if err != nil {
		return "", err
	}
	if sha := strings.TrimSpace(string(r.Stdout)); r.Code == 0 && sha != "" {
		return sha, nil
	}
	if len(bytes.TrimSpace(r.Stderr)) > 0 {
		return "", Fail("cannot find the merge base of "+a+" and "+b, r)
	}
	shallow, err := run(repo, "rev-parse", "--is-shallow-repository")
	if err == nil && strings.TrimSpace(string(shallow.Stdout)) == "true" {
		return "", Errorf("%s and %s have no common ancestor in this shallow clone; fetch the full history (git fetch --unshallow, or fetch-depth: 0 for actions/checkout)", a, b)
	}
	return "", Errorf("%s and %s have no common ancestor", a, b)
}

// Files reads the files under dir, a slash-separated path from the
// repository root, as they are at commit, without checking anything out. It
// keeps only files whose base name keep accepts, keyed by their path from the
// repository root. A kept entry that is a symbolic link, or larger than
// maxBytes, is an error. A dir that does not exist at commit gives no files.
func Files(repo, commit, dir string, keep func(name string) bool, maxBytes int64) (map[string][]byte, error) {
	r, err := run(repo, "ls-tree", "-r", "-z", "-l", "--full-tree", commit, "--", dir)
	if err != nil {
		return nil, err
	}
	if r.Code != 0 {
		return nil, Fail("cannot list "+dir+" at "+commit, r)
	}
	files := map[string][]byte{}
	for _, entry := range bytes.Split(r.Stdout, []byte{0}) {
		if len(entry) == 0 {
			continue
		}
		meta, name, ok := strings.Cut(string(entry), "\t")
		fields := strings.Fields(meta)
		if !ok || len(fields) != 4 {
			return nil, Errorf("unexpected git ls-tree output: %q", entry)
		}
		mode, kind, object, size := fields[0], fields[1], fields[2], fields[3]
		if kind != "blob" || !keep(path.Base(name)) {
			continue
		}
		if mode == "120000" {
			return nil, Errorf("%s:%s is a symbolic link; feature files must be regular files", short(commit), name)
		}
		if n, err := strconv.ParseInt(size, 10, 64); err != nil || n > maxBytes {
			return nil, Errorf("%s:%s is larger than %d bytes", short(commit), name, maxBytes)
		}
		blob, err := run(repo, "cat-file", "blob", object)
		if err != nil {
			return nil, err
		}
		if blob.Code != 0 {
			return nil, Fail("cannot read "+name+" at "+commit, blob)
		}
		files[name] = blob.Stdout
	}
	return files, nil
}

// Short abbreviates a full SHA to 12 characters for messages.
func Short(sha string) string { return short(sha) }

func short(sha string) string {
	if len(sha) > 12 {
		return sha[:12]
	}
	return sha
}
