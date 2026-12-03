"""Integration tests for the git helpers (feature 002, TASK-005).

They run against real temporary repositories built with the ``git`` binary.
Covers FR-003 (commit observed from git), FR-005 (files and merge base at a ref, AC-007)
and NFR-003 (reading leaves the repository unchanged, AC-010).
"""

from __future__ import annotations

import os
import shutil
import subprocess
import tempfile
import unittest
from pathlib import Path
from unittest import mock

from craftrail.status import git
from craftrail.status.git import GitError

IDENTITY = [
    "-c",
    "user.name=Test",
    "-c",
    "user.email=test@example.com",
    "-c",
    "commit.gpgsign=false",
]


def run_git(repo: Path, *args: str) -> str:
    env = {k: v for k, v in os.environ.items() if not k.startswith("GIT_")}
    env["GIT_CONFIG_GLOBAL"] = os.devnull
    env["GIT_CONFIG_SYSTEM"] = os.devnull
    done = subprocess.run(
        ["git", "-C", str(repo), *IDENTITY, *args],
        capture_output=True,
        text=True,
        check=True,
        env=env,
    )
    return done.stdout.strip()


def init_repo(repo: Path) -> None:
    repo.mkdir(parents=True, exist_ok=True)
    run_git(repo, "init", "-q")


def commit_file(repo: Path, name: str, text: str, message: str = "change") -> str:
    target = repo / name
    target.parent.mkdir(parents=True, exist_ok=True)
    target.write_text(text, encoding="utf-8")
    run_git(repo, "add", "-A")
    run_git(repo, "commit", "-q", "-m", message)
    return run_git(repo, "rev-parse", "HEAD")


def snapshot(repo: Path) -> tuple[str, dict[str, bytes]]:
    status = run_git(repo, "status", "--porcelain")
    files = {
        str(p.relative_to(repo)): p.read_bytes()
        for p in sorted(repo.rglob("*"))
        if p.is_file() and ".git" not in p.relative_to(repo).parts
    }
    index = (repo / ".git" / "index").read_bytes()
    return status, {**files, "<index>": index}


@unittest.skipUnless(shutil.which("git"), "git is not installed")
class GitHelperTests(unittest.TestCase):
    def setUp(self) -> None:
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.repo = Path(tmp.name) / "repo"
        init_repo(self.repo)
        self.first = commit_file(self.repo, "a.txt", "one\n")

    def test_head_is_the_full_sha(self) -> None:
        """FR-003: the commit is observed from git."""
        second = commit_file(self.repo, "a.txt", "two\n")
        self.assertEqual(git.head(self.repo), second)
        self.assertEqual(len(second), 40)

    def test_head_without_commits(self) -> None:
        """FR-003: an empty repository has no HEAD to stamp."""
        empty = self.repo.parent / "empty"
        init_repo(empty)
        with self.assertRaisesRegex(GitError, "no commits"):
            git.head(empty)
        with self.assertRaisesRegex(GitError, "no commits"):
            git.is_dirty(empty)

    def test_clean_tree(self) -> None:
        """AC-003: a clean tree is not dirty."""
        self.assertFalse(git.is_dirty(self.repo))

    def test_unstaged_change_is_dirty(self) -> None:
        """AC-003: an unstaged edit makes the tree dirty."""
        (self.repo / "a.txt").write_text("edited\n", encoding="utf-8")
        self.assertTrue(git.is_dirty(self.repo))

    def test_staged_change_is_dirty(self) -> None:
        """AC-003: a staged edit makes the tree dirty."""
        (self.repo / "a.txt").write_text("edited\n", encoding="utf-8")
        run_git(self.repo, "add", "a.txt")
        self.assertTrue(git.is_dirty(self.repo))

    def test_staged_new_file_is_dirty(self) -> None:
        """AC-003: a newly added (tracked) file makes the tree dirty."""
        (self.repo / "b.txt").write_text("new\n", encoding="utf-8")
        run_git(self.repo, "add", "b.txt")
        self.assertTrue(git.is_dirty(self.repo))

    def test_untracked_file_is_ignored(self) -> None:
        """AC-003: untracked files do not count."""
        (self.repo / "scratch.txt").write_text("x\n", encoding="utf-8")
        self.assertFalse(git.is_dirty(self.repo))

    def test_touched_but_unchanged_file_is_clean(self) -> None:
        """AC-003: a changed mtime alone is not a difference from HEAD."""
        os.utime(self.repo / "a.txt", (1_000_000, 1_000_000))
        self.assertFalse(git.is_dirty(self.repo))

    def test_merge_base_on_a_branch(self) -> None:
        """FR-005: the merge base of main and a feature branch is the fork point."""
        base = run_git(self.repo, "rev-parse", "HEAD")
        trunk = run_git(self.repo, "rev-parse", "--abbrev-ref", "HEAD")
        run_git(self.repo, "checkout", "-q", "-b", "feature")
        commit_file(self.repo, "f.txt", "f\n")
        run_git(self.repo, "checkout", "-q", trunk)
        commit_file(self.repo, "m.txt", "m\n")
        run_git(self.repo, "checkout", "-q", "feature")
        self.assertEqual(git.merge_base(self.repo, trunk), base)

    def test_show_existing_and_missing_file(self) -> None:
        """FR-005: files are read at a ref, not from the working tree."""
        (self.repo / "a.txt").write_text("working copy\n", encoding="utf-8")
        self.assertEqual(git.show(self.repo, "HEAD", "a.txt"), "one\n")
        self.assertIsNone(git.show(self.repo, "HEAD", "nope.txt"))

    def test_show_nested_path_and_old_ref(self) -> None:
        """FR-005: nested paths and older refs work."""
        commit_file(self.repo, "specs/001-x/spec.md", "old\n")
        old = run_git(self.repo, "rev-parse", "HEAD")
        commit_file(self.repo, "specs/001-x/spec.md", "new\n")
        self.assertEqual(git.show(self.repo, old, "specs/001-x/spec.md"), "old\n")
        self.assertEqual(git.show(self.repo, "HEAD", "specs/001-x/spec.md"), "new\n")

    def test_show_a_directory_is_an_error(self) -> None:
        """FR-005: a folder is not a file."""
        commit_file(self.repo, "specs/001-x/spec.md", "s\n")
        with self.assertRaisesRegex(GitError, "not a file"):
            git.show(self.repo, "HEAD", "specs")

    def test_show_binary_file_is_an_error(self) -> None:
        """FR-005: spec files must be UTF-8 text."""
        target = self.repo / "bin.dat"
        target.write_bytes(b"\xff\xfe\x00")
        run_git(self.repo, "add", "bin.dat")
        run_git(self.repo, "commit", "-q", "-m", "bin")
        with self.assertRaisesRegex(GitError, "UTF-8"):
            git.show(self.repo, "HEAD", "bin.dat")

    def test_unknown_ref(self) -> None:
        """FR-005: an unknown ref is a GitError."""
        for call in (
            lambda: git.merge_base(self.repo, "no-such-branch"),
            lambda: git.show(self.repo, "no-such-branch", "a.txt"),
            lambda: git.feature_folders(self.repo, "no-such-branch"),
        ):
            with self.assertRaisesRegex(GitError, "unknown ref"):
                call()

    def test_ref_starting_with_dash_is_rejected(self) -> None:
        """FR-005, NFR-003: a ref cannot smuggle in an option."""
        out = self.repo.parent / "injected"
        for ref in ("--output=" + str(out), "-h", "--"):
            with self.assertRaisesRegex(GitError, "must not start with '-'"):
                git.merge_base(self.repo, ref)
            with self.assertRaisesRegex(GitError, "must not start with '-'"):
                git.show(self.repo, ref, "a.txt")
        self.assertFalse(out.exists())

    def test_path_starting_with_dash_is_a_path(self) -> None:
        """FR-005: a path is never read as an option."""
        self.assertIsNone(git.show(self.repo, "HEAD", "--help"))

    def test_no_merge_base_for_unrelated_histories(self) -> None:
        """FR-005: unrelated histories raise a clear error."""
        run_git(self.repo, "checkout", "-q", "--orphan", "other")
        run_git(self.repo, "rm", "-rf", "-q", ".")
        commit_file(self.repo, "z.txt", "z\n")
        with self.assertRaisesRegex(GitError, "no merge base"):
            git.merge_base(self.repo, self.first)

    def test_not_a_repository(self) -> None:
        """FR-003: a plain folder, or a missing one, is not a repository."""
        plain = self.repo.parent / "plain"
        plain.mkdir()
        # Stop git from discovering a repository in a parent of the temp folder.
        with (
            mock.patch.object(git, "_environment", return_value=_ceiling_env(plain.parent)),
            self.assertRaisesRegex(GitError, "not a git repository"),
        ):
            git.head(plain)
        with self.assertRaisesRegex(GitError, "not a git repository"):
            git.head(self.repo.parent / "missing")

    def test_other_git_failures_are_not_reported_as_no_commits(self) -> None:
        """FR-003: a failure that is not an unborn HEAD keeps git's own message."""
        ownership = subprocess.CompletedProcess(
            [], 128, b"", b"fatal: detected dubious ownership in repository at '/x'\n"
        )
        with mock.patch.object(git, "_run", return_value=ownership):
            for call in (
                lambda: git.head(self.repo),
                lambda: git.is_dirty(self.repo),
                lambda: git.merge_base(self.repo, "main"),
                lambda: git.show(self.repo, "main", "a.txt"),
                lambda: git.feature_folders(self.repo, "main"),
            ):
                with self.assertRaises(GitError) as caught:
                    call()
                self.assertIn("dubious ownership", str(caught.exception))
                self.assertNotIn("no commits", str(caught.exception))
                self.assertNotIn("unknown ref", str(caught.exception))

    def test_corrupt_head_is_not_reported_as_no_commits(self) -> None:
        """FR-003: a damaged repository is reported as damaged, not as empty."""
        broken = self.repo.parent / "broken"
        init_repo(broken)
        (broken / ".git" / "HEAD").write_text("not a valid head\n", encoding="utf-8")
        with self.assertRaises(GitError) as caught:
            git.head(broken)
        self.assertNotIn("no commits", str(caught.exception))

    def test_git_not_installed(self) -> None:
        """FR-003: a missing git binary is reported as such."""
        with (
            mock.patch.object(subprocess, "run", side_effect=FileNotFoundError("git")),
            self.assertRaisesRegex(GitError, "git is not installed"),
        ):
            git.head(self.repo)

    def test_git_failure_message_is_surfaced(self) -> None:
        """FR-005: an unexpected git failure keeps git's own message."""
        failed = subprocess.CompletedProcess([], 128, b"", b"fatal: boom\n")
        with (
            mock.patch.object(git, "_run", return_value=failed),
            self.assertRaisesRegex(GitError, "boom"),
        ):
            _status_only(self.repo)
        quiet = subprocess.CompletedProcess([], 1, b"", b"")
        self.assertEqual(str(git._fail("what", quiet)), "what")

    def test_git_read_failures_are_reported(self) -> None:
        """FR-005: a failing git read surfaces as GitError, not as a missing file."""
        failed = subprocess.CompletedProcess([], 128, b"", b"fatal: broken\n")
        listed = subprocess.CompletedProcess([], 0, f"100644 blob {'a' * 40}\tf\0".encode(), b"")
        sha = "a" * 40
        with mock.patch.object(git, "_resolve", return_value=sha):
            with mock.patch.object(git, "_run", return_value=failed):
                with self.assertRaisesRegex(GitError, "broken"):
                    git.show(self.repo, "HEAD", "f")
                with self.assertRaisesRegex(GitError, "broken"):
                    git.feature_folders(self.repo, "HEAD")
            with (
                mock.patch.object(git, "_run", side_effect=[listed, failed]),
                self.assertRaisesRegex(GitError, "broken"),
            ):
                git.show(self.repo, "HEAD", "f")

    def test_list_feature_folders(self) -> None:
        """FR-005: only specs/NNN-name folders are listed, at the given ref."""
        commit_file(self.repo, "specs/002-b/spec.md", "b\n")
        commit_file(self.repo, "specs/001-a/spec.md", "a\n")
        commit_file(self.repo, "specs/README.md", "r\n")
        commit_file(self.repo, "specs/notes/x.md", "n\n")
        before = run_git(self.repo, "rev-parse", "HEAD~3")
        self.assertEqual(git.feature_folders(self.repo, "HEAD"), ["001-a", "002-b"])
        self.assertEqual(git.feature_folders(self.repo, before), ["002-b"])
        self.assertEqual(git.feature_folders(self.repo, self.first), [])

    def test_global_config_does_not_change_results(self) -> None:
        """FR-005: the caller's git config cannot change what helpers return."""
        config = self.repo.parent / "gitconfig"
        config.write_text("[core]\n\tquotePath = true\n[alias]\n\trev-parse = status\n")
        with mock.patch.dict(os.environ, {"GIT_CONFIG_GLOBAL": str(config), "GIT_DIR": "/nope"}):
            self.assertEqual(git.head(self.repo), self.first)

    def test_helpers_leave_the_repository_unchanged(self) -> None:
        """NFR-003, AC-010: status and contents are identical after every helper."""
        run_git(self.repo, "branch", "side")
        (self.repo / "a.txt").write_text("edited\n", encoding="utf-8")
        (self.repo / "untracked.txt").write_text("u\n", encoding="utf-8")
        os.utime(self.repo / "a.txt", (1_000_000, 1_000_000))
        before = snapshot(self.repo)
        git.head(self.repo)
        git.is_dirty(self.repo)
        git.merge_base(self.repo, "side")
        git.show(self.repo, "HEAD", "a.txt")
        git.show(self.repo, "HEAD", "missing.txt")
        git.feature_folders(self.repo, "HEAD")
        self.assertEqual(snapshot(self.repo), before)


def _ceiling_env(ceiling: Path) -> dict[str, str]:
    env = {k: v for k, v in os.environ.items() if not k.startswith("GIT_")}
    env.update(
        GIT_CONFIG_GLOBAL=os.devnull,
        GIT_CONFIG_SYSTEM=os.devnull,
        GIT_CEILING_DIRECTORIES=str(ceiling),
    )
    return env


def _status_only(repo: Path) -> bool:
    """Call is_dirty with head() already satisfied, so the status failure is reached."""
    with mock.patch.object(git, "head", return_value="x"):
        return git.is_dirty(repo)


if __name__ == "__main__":
    unittest.main()
