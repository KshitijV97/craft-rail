"""Read-only helpers around the ``git`` binary (feature 002, FR-003, FR-005, NFR-003).

Git runs through ``subprocess.run`` with an argument list, never a shell. Nothing here
writes to the repository: ``GIT_OPTIONAL_LOCKS=0`` stops reads from refreshing the index.
"""

from __future__ import annotations

import os
import re
import subprocess
from pathlib import Path

__all__ = ["GitError", "feature_folders", "head", "is_dirty", "merge_base", "show"]

_FEATURE_FOLDER = re.compile(r"^specs/(\d{3}-[^/]+)$")


class GitError(Exception):
    """A git read failed. The message says why in terms a user can act on."""


def _environment() -> dict[str, str]:
    """Environment for git: no inherited ``GIT_*`` variables, no global or system config.

    Dropping ``GIT_DIR``, ``GIT_INDEX_FILE`` and friends matters under git hooks, which set
    them and would otherwise point every command at the wrong repository.
    """
    env = {k: v for k, v in os.environ.items() if not k.startswith("GIT_")}
    env.update(
        {
            "GIT_OPTIONAL_LOCKS": "0",
            "GIT_CONFIG_GLOBAL": os.devnull,
            "GIT_CONFIG_SYSTEM": os.devnull,
            "GIT_CONFIG_NOSYSTEM": "1",
            "GIT_TERMINAL_PROMPT": "0",
            "LC_ALL": "C",
        }
    )
    return env


def _run(repo: Path, args: list[str]) -> subprocess.CompletedProcess[bytes]:
    if not Path(repo).is_dir():
        raise GitError(f"not a git repository: {repo} is not a directory")
    try:
        proc = subprocess.run(
            ["git", "-C", str(repo), *args],
            capture_output=True,
            check=False,
            env=_environment(),
            stdin=subprocess.DEVNULL,
        )
    except FileNotFoundError as exc:
        raise GitError("git is not installed or is not on PATH") from exc
    if proc.returncode != 0 and b"not a git repository" in proc.stderr:
        raise GitError(f"not a git repository: {repo}")
    return proc


def _fail(what: str, proc: subprocess.CompletedProcess[bytes]) -> GitError:
    detail = proc.stderr.decode("utf-8", errors="replace").strip()
    return GitError(f"{what}: {detail}" if detail else what)


def _text(data: bytes, what: str) -> str:
    try:
        return data.decode("utf-8")
    except UnicodeDecodeError as exc:
        raise GitError(f"{what} is not valid UTF-8") from exc


def _resolve(repo: Path, ref: str) -> str:
    """Return the commit SHA that ``ref`` names, or raise ``GitError``."""
    if ref.startswith("-"):
        raise GitError(f"invalid ref {ref!r}: a ref must not start with '-'")
    proc = _run(repo, ["rev-parse", "--verify", "--quiet", "--end-of-options", f"{ref}^{{commit}}"])
    sha = proc.stdout.decode("ascii", errors="replace").strip()
    if proc.returncode == 0 and sha:
        return sha
    # `--verify --quiet` fails silently when the name is not a commit; any text on stderr
    # means a different failure (for example "dubious ownership"), which must not be hidden.
    if proc.stderr.strip():
        raise _fail(f"cannot resolve ref {ref!r}", proc)
    raise GitError(f"unknown ref {ref!r}")


def head(repo: Path) -> str:
    """Return the full SHA of ``HEAD``."""
    proc = _run(repo, ["rev-parse", "--verify", "--quiet", "HEAD^{commit}"])
    sha = proc.stdout.decode("ascii", errors="replace").strip()
    if proc.returncode == 0 and sha:
        return sha
    # A quiet failure means HEAD names no commit. Text on stderr means something else went
    # wrong, and git's own message is the useful one.
    if proc.stderr.strip():
        raise _fail(f"cannot read HEAD in {repo}", proc)
    raise GitError(f"no commits yet in {repo}: HEAD does not name a commit")


def is_dirty(repo: Path) -> bool:
    """True when a tracked file differs from ``HEAD`` (staged or not); untracked files do not."""
    head(repo)
    proc = _run(repo, ["status", "--porcelain", "--untracked-files=no", "--ignore-submodules=none"])
    if proc.returncode != 0:
        raise _fail("git status failed", proc)
    return bool(proc.stdout.strip())


def merge_base(repo: Path, ref: str) -> str:
    """Return the merge base of ``ref`` and ``HEAD``."""
    sha = _resolve(repo, ref)
    proc = _run(repo, ["merge-base", "HEAD", sha])
    base = proc.stdout.decode("ascii", errors="replace").strip()
    if proc.returncode != 0 and proc.stderr.strip():
        raise _fail("git merge-base failed", proc)
    if proc.returncode != 0 or not base:
        raise GitError(
            f"no merge base between {ref!r} and HEAD "
            "(unrelated histories, or a shallow clone: fetch more history)"
        )
    return base


def show(repo: Path, ref: str, path: str) -> str | None:
    """Return the text of ``path`` at ``ref``, or ``None`` if it does not exist there."""
    sha = _resolve(repo, ref)
    listing = _run(repo, ["ls-tree", "-z", sha, "--", path])
    if listing.returncode != 0:
        raise _fail(f"cannot read {path!r} at {ref!r}", listing)
    if not listing.stdout:
        return None
    entry = listing.stdout.split(b"\0", 1)[0].split(b"\t", 1)[0].split()
    if entry[1] != b"blob":
        raise GitError(f"{path!r} at {ref!r} is not a file")
    blob = _run(repo, ["cat-file", "blob", entry[2].decode("ascii")])
    if blob.returncode != 0:
        raise _fail(f"cannot read {path!r} at {ref!r}", blob)
    return _text(blob.stdout, f"{path!r} at {ref!r}")


def feature_folders(repo: Path, ref: str) -> list[str]:
    """Return the ``NNN-name`` feature folders under ``specs/`` at ``ref``, sorted."""
    sha = _resolve(repo, ref)
    proc = _run(repo, ["ls-tree", "-d", "--name-only", "-z", sha, "specs/"])
    if proc.returncode != 0:
        raise _fail(f"cannot list specs/ at {ref!r}", proc)
    names = _text(proc.stdout, "the specs/ listing").split("\0")
    found = (_FEATURE_FOLDER.match(name) for name in names if name)
    return sorted(m.group(1) for m in found if m)
