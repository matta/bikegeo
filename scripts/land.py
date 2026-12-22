#!/usr/bin/env python3
"""Land the current branch on main, or push unpushed commits on main.

Copied from Pebble's repository, where the checks to pass before a push are called
the gauntlet. Here the gauntlet is `make pre-commit`. The names stay the same so
that a fix to either copy is easy to carry to the other.

Rules to keep when changing this script:

1. Local main moves only after the push succeeds. Until then, a merge is made
   and tested on a detached HEAD. If main moved first, a failed landing would
   leave the merge on it, and the next run would see the branch as already
   merged although origin/main doesn't have it.
2. What is pushed is exactly the commit that the gauntlet tested.
3. Any failure before the push returns to the starting branch (aborting any
   in-progress merge first), so that the same command can be run again. The
   exception is when someone else moved HEAD in this checkout during the
   gauntlet: then it is left where they put it.
4. Main's first-parent history only grows: the previous main always stays in it.
   Fast-forward main to the branch when that holds, and merge only when it
   doesn't: if main has moved, or was merged into the branch.
5. Nothing is forced. If someone else pushes during the gauntlet, our push is
   rejected, and the next run starts from the new origin/main.
6. Always lands the currently checked-out branch (no branch argument).
7. Only the branch that just landed is deleted, and only while it still points
   at a commit that landed. Git does that comparison as part of the delete, so
   a commit that arrives at the last moment is never lost.

Refs are fully qualified (`refs/heads/...`, `refs/remotes/origin/main`) where
git accepts them, because git resolves bare names to tags first. `git switch`
is the exception: it takes a bare branch name and always resolves a branch.

Use only the standard library and Python 3.9, the version that macOS ships, so
that a plain `python3` can run this.
"""

from __future__ import annotations

import argparse
import os
import signal
import subprocess
import sys
from dataclasses import dataclass
from pathlib import Path

MAIN_BRANCH = "main"
MAIN_REF = "refs/heads/main"
ORIGIN_MAIN_REF = "refs/remotes/origin/main"
IN_PROGRESS_REFS = (
    ("MERGE_HEAD", "merge"),
    ("CHERRY_PICK_HEAD", "cherry-pick"),
    ("REVERT_HEAD", "revert"),
)
GAUNTLET_CMD = ("make", "pre-commit")


class LandError(Exception):
    """Expected, user-facing failure during landing."""


class GauntletDirtyError(LandError):
    """Raised when `make pre-commit` succeeds but leaves modified/untracked files."""


class HeadMovedError(LandError):
    """Raised when someone commits or switches branches here during the gauntlet."""


class Interrupted(KeyboardInterrupt):
    """A signal asked us to stop. As a KeyboardInterrupt, it makes `subprocess`
    give a running git a moment to exit and remove its lock files.
    """

    def __init__(self, signum: int) -> None:
        super().__init__()
        self.signum = signum


@dataclass(frozen=True)
class WorktreeInfo:
    path: Path
    prunable: bool


def git(
    *args: str,
    cwd: Path | None = None,
    check: bool = True,
    capture: bool = True,
) -> subprocess.CompletedProcess[str]:
    """Run `git *args` in `cwd`, or in the current directory, and wait for it.

    check: raise LandError if git fails. Pass False when a failure is an answer,
        as with `merge-base --is-ancestor`, needs its own message, or doesn't
        matter. Only `returncode` then tells the caller that git failed.
    capture: return git's output in `stdout` and `stderr`, and show the user
        nothing. Pass False for commands whose output the user should see, such as
        merge and push. `stdout` and `stderr` are then None.

    Captured output is unmodified, so it usually ends in a newline.
    """
    res = subprocess.run(
        ("git", *args),
        cwd=cwd,
        text=True,
        capture_output=capture,
        check=False,
    )
    if check and res.returncode != 0:
        detail = (res.stderr or "").strip() if capture else ""
        msg = f"git {' '.join(args)} failed (exit {res.returncode})"
        if detail:
            msg = f"{msg}: {detail}"
        raise LandError(msg)
    return res


def ref_exists(ref: str, cwd: Path | None = None) -> bool:
    return git("show-ref", "--verify", "--quiet", ref, cwd=cwd, check=False).returncode == 0


def rev_parse(ref: str, cwd: Path | None = None) -> str:
    return git("rev-parse", "--verify", ref, cwd=cwd).stdout.strip()


def is_ancestor(ancestor: str, descendant: str) -> bool:
    res = git("merge-base", "--is-ancestor", ancestor, descendant, check=False)
    if res.returncode == 0:
        return True
    if res.returncode == 1:
        return False
    detail = res.stderr.strip()
    raise LandError(
        f"git merge-base failed checking {ancestor} vs {descendant}: "
        f"{detail or f'exit {res.returncode}'}"
    )


def require_clean(worktree: Path) -> None:
    """Stop unless everything in `worktree` is committed and no sequencer op is active."""
    for ref, label in IN_PROGRESS_REFS:
        if git("rev-parse", "--quiet", "--verify", ref, cwd=worktree, check=False).returncode == 0:
            raise LandError(f"unfinished {label} in {worktree}; commit or abort it first")

    # Count untracked files too, since they may be files that someone forgot to
    # add. The flag is needed because the user's Git config can hide them.
    status = git("status", "--porcelain", "--untracked-files=normal", cwd=worktree).stdout
    if status.strip():
        short = git("status", "--short", "--untracked-files=normal", cwd=worktree).stdout
        sys.stderr.write(short)
        raise LandError(f"uncommitted changes in {worktree}; commit or discard them first")


def worktree_of(branch: str) -> WorktreeInfo | None:
    """Return the worktree that has `branch` checked out, if any."""
    target_line = f"branch refs/heads/{branch}"
    output = git("worktree", "list", "--porcelain").stdout
    for stanza in output.strip().split("\n\n"):
        lines = stanza.splitlines()
        path: str | None = None
        matched = False
        prunable = False
        for line in lines:
            if line.startswith("worktree "):
                path = line[len("worktree ") :]
            elif line == target_line:
                matched = True
            elif line == "prunable" or line.startswith("prunable "):
                prunable = True
        if matched and path is not None:
            return WorktreeInfo(path=Path(path), prunable=prunable)
    return None


def run_gauntlet() -> str:
    """Run the gauntlet on HEAD and return the commit that it tested.

    Push the returned commit, never HEAD or a branch: either can move while the
    gauntlet runs, because people and agents share this checkout.
    """
    tested = rev_parse("HEAD")
    res = subprocess.run(GAUNTLET_CMD, check=False)
    # Check this first: if HEAD moved, the other results say nothing about `tested`.
    if rev_parse("HEAD") != tested:
        raise HeadMovedError(
            f"HEAD moved away from {tested[:12]} during make pre-commit, so someone else is using "
            "this checkout; nothing was pushed, and HEAD was left where it is. "
            "Switch back to the branch you are landing, then land again"
        )
    if res.returncode != 0:
        raise LandError("make pre-commit failed; nothing was pushed")

    # Stop if the gauntlet changed any files, such as by reformatting them. It
    # then tested those files, not the ones in the commit that we would push.
    status = git("status", "--porcelain", "--untracked-files=normal").stdout
    if status.strip():
        short = git("status", "--short", "--untracked-files=normal").stdout
        sys.stderr.write(short)
        raise GauntletDirtyError("make pre-commit changed files; nothing was pushed")
    return tested


def push_to_main(commit: str) -> None:
    res = git("push", "origin", f"{commit}:{MAIN_REF}", check=False, capture=False)
    if res.returncode != 0:
        raise LandError(
            "the push failed. If origin/main moved, run 'make land' again; "
            "don't follow git's hint to run 'git pull'"
        )


def return_to(branch: str) -> bool:
    """Return to `branch` after a failure or when leaving another worktree's main alone."""
    if git("rev-parse", "--quiet", "--verify", "MERGE_HEAD", check=False).returncode == 0:
        git("merge", "--abort", check=False, capture=False)

    res = git("switch", "--quiet", branch, check=False, capture=False)
    if res.returncode != 0:
        print(
            f"hint: you are on a detached HEAD; deal with the changes above, "
            f"then run 'git switch {branch}'",
            file=sys.stderr,
        )
        return False
    return True


def delete_landed_branch(branch: str, merged: str, landed: str) -> None:
    """Delete `branch` here and on origin. The landing is done, so never fail.

    `merged` is the branch commit that landed, and `landed` is main's new commit.
    They are the same after a fast-forward.
    """
    ref = f"refs/heads/{branch}"

    # Keep the branch if another worktree has it checked out.
    worktree = worktree_of(branch)
    if worktree is not None:
        print(f"Kept local branch '{branch}': it is checked out in {worktree.path}.")
        return
    # Delete the branch only if it still points at the commit that we merged, so
    # that newer commits are kept. `git branch -d` can't make that comparison.
    if git("update-ref", "-d", ref, merged, check=False).returncode != 0:
        print(f"Kept local branch '{branch}': it has changed since it was merged.")
        return
    # Remove the branch's settings, such as its upstream, so that a new branch
    # with the same name doesn't inherit them. update-ref leaves them behind.
    git("config", "--remove-section", f"branch.{branch}", check=False)
    print(f"Deleted local branch '{branch}' (was {merged[:12]}).")

    # Find the copy on origin by the branch's name, never by its upstream. A
    # branch created from origin/main has main as its upstream, and following it
    # would delete main.
    listed = git("ls-remote", "origin", ref, check=False)
    if listed.returncode != 0:
        print(f"Kept '{branch}' on origin, if it is there: could not read origin.")
        return
    # Take only the exact name. ls-remote also lists longer names that end in it,
    # such as refs/original/refs/heads/<branch>.
    refs = [line.split("\t") for line in listed.stdout.splitlines()]
    commits = [commit for commit, name in refs if name == ref]
    if not commits:
        return
    # Keep the copy if it has commits that didn't land. Any failure counts as
    # that: git also fails if the commit isn't in this clone, and what landed is.
    if git("merge-base", "--is-ancestor", commits[0], landed, check=False).returncode != 0:
        print(f"Kept '{branch}' on origin: it has commits that did not land.")
        return
    # Delete the copy only if it still points at the commit that we just checked,
    # in case someone pushes to it meanwhile. Despite its name, the option makes
    # the push stricter. Always name the commit: otherwise git expects whatever
    # the last fetch saw, which may be a newer commit that we haven't checked.
    lease = f"--force-with-lease={ref}:{commits[0]}"
    deleted = git("push", "--quiet", lease, "origin", f":{ref}", check=False)
    if deleted.returncode != 0:
        sys.stderr.write(deleted.stderr)
        print(f"Kept '{branch}' on origin: origin refused to delete it, or it has changed.")
        return
    print(f"Deleted '{branch}' on origin (was {commits[0][:12]}).")


def extends_origin_main(commit: str) -> bool:
    """Return whether main can fast-forward to `commit` without breaking rule 4.

    It isn't enough that origin/main is an ancestor. It still is one after it was
    merged into a branch or a diverged main, but as the second parent, and a
    fast-forward would then take it out of main's first-parent history.
    """
    first_parents = git("rev-list", "--first-parent", commit).stdout.split()
    return rev_parse(ORIGIN_MAIN_REF) in first_parents


def merge_onto_origin_main(branch: str, commit: str) -> None:
    """Merge `commit`, the tip of `branch`, into origin/main on a detached HEAD."""
    # --detach keeps local main untouched until push succeeds and works even
    # when main is checked out in another worktree.
    git("switch", "--quiet", "--detach", ORIGIN_MAIN_REF, capture=False)

    # --no-ff because the caller needs a merge commit here: if the branch
    # back-merged main, git could fast-forward instead, which breaks rule 4.
    # -m names the branch in the message, since we merge a commit.
    merge = git(
        "merge",
        "--no-ff",
        "--no-squash",
        "--commit",
        "-m",
        f"Merge branch '{branch}'",
        commit,
        check=False,
        capture=False,
    )
    if merge.returncode != 0:
        if git("rev-parse", "--quiet", "--verify", "MERGE_HEAD", check=False).returncode == 0:
            git("merge", "--abort", check=False, capture=False)
        raise LandError(
            f"could not merge '{branch}'; on '{branch}', run 'git merge origin/main', "
            "resolve and commit, then land again"
        )


def land_main() -> None:
    """Push unpushed commits made directly on local main."""
    if is_ancestor(MAIN_REF, ORIGIN_MAIN_REF):
        if rev_parse(MAIN_REF) == rev_parse(ORIGIN_MAIN_REF):
            raise LandError("nothing to land: main is already up to date with origin/main")
        raise LandError(
            "nothing to land: local main is behind origin/main; run 'git pull --ff-only'"
        )

    if not extends_origin_main(MAIN_REF):
        raise LandError(
            "local main has diverged from origin/main, or had origin/main merged into it; "
            "move local commits to a branch "
            "(git branch <name> && git reset --hard origin/main), switch to it, and run 'make land'"
        )

    try:
        tested = run_gauntlet()
    except GauntletDirtyError:
        raise LandError(
            "make pre-commit changed files; nothing was pushed. Commit the changes, then land again"
        ) from None

    push_to_main(tested)
    print("Landed main on origin/main.")


def land_branch(branch: str) -> None:
    """Merge `branch` if main can't fast-forward to it, then test, push, and update main."""
    branch_ref = f"refs/heads/{branch}"
    if not ref_exists(MAIN_REF):
        raise LandError("local branch 'main' does not exist")

    # Land this commit, not the branch, so that we know exactly what landed.
    branch_sha = rev_parse(branch_ref)
    if is_ancestor(branch_sha, ORIGIN_MAIN_REF):
        raise LandError(f"nothing to land: origin/main already contains '{branch}'")

    if not is_ancestor(MAIN_REF, ORIGIN_MAIN_REF):
        unpushed = git("log", "--oneline", f"{ORIGIN_MAIN_REF}..{MAIN_REF}").stdout
        sys.stderr.write(unpushed)
        raise LandError(
            "local main has the unpushed commits above; land them first with 'make land' on main, "
            "or move them to a branch"
        )

    pushed = False
    landed_sha = ""
    try:
        # If main can fast-forward to the branch, stay on it: it is already the
        # commit to test and push.
        if not extends_origin_main(branch_sha):
            merge_onto_origin_main(branch, branch_sha)

        landed_sha = run_gauntlet()
        push_to_main(landed_sha)
        pushed = True
    except HeadMovedError:
        raise
    except GauntletDirtyError:
        returned = return_to(branch)
        if returned:
            raise LandError(
                "make pre-commit changed files; nothing was pushed. "
                f"Commit the changes on '{branch}', then land again"
            ) from None
        raise LandError(
            f"make pre-commit changed files on the merged tree and git could not carry them back to '{branch}'; "
            "nothing was pushed. Do not commit on detached HEAD — inspect or discard the changes, "
            f"run 'git switch {branch}', merge origin/main if needed, run 'make pre-commit', commit, then land again"
        ) from None
    except BaseException:
        if not pushed:
            return_to(branch)
        raise

    print(f"Landed '{branch}' on origin/main ({landed_sha[:12]}).")

    main_wt = worktree_of(MAIN_BRANCH)
    if main_wt is not None:
        return_to(branch)
        if main_wt.prunable:
            print(
                f"Local main is recorded on a missing worktree ({main_wt.path}); "
                "run 'git worktree prune', then switch to main and run 'git pull --ff-only'."
            )
        else:
            print(
                f"Local main is checked out in {main_wt.path}; run 'git pull --ff-only' there."
            )
        return

    try:
        git("switch", "--quiet", MAIN_BRANCH, capture=False)
        git("merge", "--quiet", "--ff-only", landed_sha, capture=False)
    except LandError as exc:
        raise LandError(
            f"'{branch}' was ALREADY pushed to origin/main ({landed_sha[:12]}), "
            f"but updating local main failed: {exc}. "
            "Switch to main and run 'git pull --ff-only'."
        ) from None

    delete_landed_branch(branch, merged=branch_sha, landed=landed_sha)


def stop_on_signals() -> None:
    """Turn signals into exceptions, so that a killed landing still cleans up.

    By default Python does this only for Ctrl-C. SIGTERM (such as an agent's
    command timeout) and SIGHUP (a closed terminal) would end it on the spot.
    """
    signals = [signal.SIGINT, signal.SIGTERM, signal.SIGHUP]
    # Keep ignoring what the caller ignores, such as SIGHUP under nohup.
    signals = [s for s in signals if signal.getsignal(s) != signal.SIG_IGN]

    def handler(signum: int, _frame: object) -> None:
        # Don't let a second signal interrupt the cleanup.
        for s in signals:
            signal.signal(s, signal.SIG_IGN)
        raise Interrupted(signum)

    for s in signals:
        signal.signal(s, handler)


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(
        prog="make land",
        description="Land the current branch on main: fast-forward or merge, run make pre-commit, push.",
    )
    parser.parse_args(argv)
    stop_on_signals()

    try:
        repo_root = Path(git("rev-parse", "--show-toplevel").stdout.strip())
        os.chdir(repo_root)

        current = git("branch", "--show-current").stdout.strip()
        if not current:
            raise LandError("HEAD is detached; switch to main or a branch first")

        require_clean(repo_root)
        # Update origin/main, which every check below relies on. Name both refs,
        # because a plain fetch doesn't update it in a single-branch clone.
        git("fetch", "origin", f"+{MAIN_REF}:{ORIGIN_MAIN_REF}", capture=False)

        if current == MAIN_BRANCH:
            land_main()
        else:
            land_branch(current)
    except LandError as exc:
        print(f"error: {exc}", file=sys.stderr)
        return 1
    except Interrupted as exc:
        return 128 + exc.signum
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
