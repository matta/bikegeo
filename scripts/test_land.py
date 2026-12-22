#!/usr/bin/env -S uv run --script
# /// script
# requires-python = ">=3.9"
# dependencies = ["pytest", "pytest-xdist"]
# ///
"""Integration tests for scripts/land.py against real temporary Git repositories.

They run in parallel, because each one starts dozens of processes. To run some of
them: `uv run scripts/test_land.py -k conflict`.
"""

from __future__ import annotations

import os
import shutil
import signal
import subprocess
import sys
import tempfile
import time
import unittest
from pathlib import Path
from unittest import mock

REPO_ROOT = Path(__file__).resolve().parent.parent
LAND_SCRIPT = REPO_ROOT / "scripts" / "land.py"

# Keep the developer's Git settings out, such as commit signing or merge.ff, and
# any GIT_DIR that a hook sets, which would point these tests at the real repo.
ENV = {k: v for k, v in os.environ.items() if not k.startswith("GIT_")}
ENV |= {"GIT_CONFIG_GLOBAL": os.devnull, "GIT_CONFIG_NOSYSTEM": "1"}
# Put the directory of the real git first in PATH, to make the tests faster. On
# macOS, /usr/bin/git is a launcher that more than doubles the time of each call.
GIT_BIN = subprocess.run(
    ("git", "--exec-path"), check=True, text=True, capture_output=True
).stdout.strip()
ENV["PATH"] = GIT_BIN + os.pathsep + ENV["PATH"]


def run(
    *args: str,
    cwd: Path,
    check: bool = True,
) -> subprocess.CompletedProcess[str]:
    return subprocess.run(
        args,
        cwd=cwd,
        check=check,
        text=True,
        capture_output=True,
        env=ENV,
    )


def git(*args: str, cwd: Path, check: bool = True) -> subprocess.CompletedProcess[str]:
    return run("git", *args, cwd=cwd, check=check)


class TempRepo:
    """A temporary bare origin remote paired with a working clone."""

    def __init__(self, tmp: Path, *, include_land_script: bool = True) -> None:
        self.tmp = tmp
        self.origin = tmp / "origin.git"
        self.work = tmp / "work"

        run("git", "init", "--bare", "-b", "main", str(self.origin), cwd=tmp)
        run("git", "clone", str(self.origin), str(self.work), cwd=tmp)
        self.configure_identity(self.work)

        self.set_gauntlet("@echo GAUNTLET_OK")
        if include_land_script:
            self.install_land_script(self.work)
        git("add", "-A", cwd=self.work)
        git("commit", "-m", "init", cwd=self.work)
        git("push", "-u", "origin", "main", cwd=self.work)

    @staticmethod
    def configure_identity(repo: Path) -> None:
        git("config", "user.name", "Test User", cwd=repo)
        git("config", "user.email", "test@example.com", cwd=repo)

    def install_land_script(self, repo: Path) -> None:
        scripts_dir = repo / "scripts"
        scripts_dir.mkdir(exist_ok=True)
        dest = scripts_dir / "land.py"
        shutil.copy2(LAND_SCRIPT, dest)
        dest.chmod(0o755)

    def set_gauntlet(self, body: str, repo: Path | None = None) -> None:
        target_repo = repo or self.work
        # Make reads a single $ as the start of one of its own variables.
        lines = body.replace("$", "$$").splitlines()
        content = (
            ".PHONY: pre-commit\npre-commit:\n"
            + "\n".join(f"\t{line}" for line in lines)
            + "\n"
        )
        (target_repo / "Makefile").write_text(content, encoding="utf-8")

    def commit_file(
        self,
        rel_path: str,
        content: str,
        message: str,
        repo: Path | None = None,
    ) -> str:
        target_repo = repo or self.work
        path = target_repo / rel_path
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(content, encoding="utf-8")
        git("add", rel_path, cwd=target_repo)
        git("commit", "-m", message, cwd=target_repo)
        return self.rev_parse("HEAD", repo=target_repo)

    def rev_parse(self, ref: str, repo: Path | None = None) -> str:
        return git("rev-parse", ref, cwd=repo or self.work).stdout.strip()

    def current_branch(self, repo: Path | None = None) -> str:
        return git("branch", "--show-current", cwd=repo or self.work).stdout.strip()

    def push_from_other_clone(self, rel_path: str, content: str, message: str) -> str:
        other = self.tmp / f"other-{len(list(self.tmp.glob('other-*')))}"
        run("git", "clone", str(self.origin), str(other), cwd=self.tmp)
        self.configure_identity(other)
        sha = self.commit_file(rel_path, content, message, repo=other)
        git("push", "origin", "main", cwd=other)
        return sha

    def origin_main(self) -> str:
        return self.rev_parse("refs/heads/main", repo=self.origin)

    def origin_subjects(self, *args: str) -> list[str]:
        return git("log", "--format=%s", *args, "main", cwd=self.origin).stdout.splitlines()

    def has_branch(self, branch: str, repo: Path | None = None) -> bool:
        ref = f"refs/heads/{branch}"
        return (
            git("show-ref", "--verify", "--quiet", ref, cwd=repo or self.work, check=False).returncode
            == 0
        )

    def run_land(
        self,
        *extra_args: str,
        cwd: Path | None = None,
        script: Path | None = None,
    ) -> subprocess.CompletedProcess[str]:
        work_cwd = cwd or self.work
        land_py = script or (work_cwd / "scripts" / "land.py")
        return run(
            sys.executable,
            str(land_py),
            *extra_args,
            cwd=work_cwd,
            check=False,
        )


class LandTest(unittest.TestCase):
    def setUp(self) -> None:
        self._tmpdir = tempfile.TemporaryDirectory()
        self.tmp = Path(self._tmpdir.name)

    def tearDown(self) -> None:
        self._tmpdir.cleanup()

    def test_rejects_extra_arguments(self) -> None:
        repo = TempRepo(self.tmp)
        res = repo.run_land("some-branch")
        self.assertNotEqual(res.returncode, 0)
        self.assertIn("unrecognized arguments", res.stderr)

    def test_rejects_detached_head(self) -> None:
        repo = TempRepo(self.tmp)
        git("switch", "--detach", "HEAD", cwd=repo.work)
        res = repo.run_land()
        self.assertNotEqual(res.returncode, 0)
        self.assertIn("detached", res.stderr.lower())

    def test_rejects_uncommitted_tracked_change(self) -> None:
        repo = TempRepo(self.tmp)
        (repo.work / "Makefile").write_text("# dirty\n", encoding="utf-8")
        res = repo.run_land()
        self.assertNotEqual(res.returncode, 0)
        self.assertIn("uncommitted changes", res.stderr)

    def test_rejects_untracked_file_even_with_show_untracked_files_no(self) -> None:
        repo = TempRepo(self.tmp)
        git("config", "status.showUntrackedFiles", "no", cwd=repo.work)
        (repo.work / "untracked.txt").write_text("hi\n", encoding="utf-8")
        res = repo.run_land()
        self.assertNotEqual(res.returncode, 0)
        self.assertIn("uncommitted changes", res.stderr)

    def test_rejects_unfinished_merge_resolved_to_ours(self) -> None:
        repo = TempRepo(self.tmp)
        git("switch", "-c", "other", cwd=repo.work)
        repo.commit_file("conflict.txt", "other\n", "other")
        git("switch", "main", cwd=repo.work)
        repo.commit_file("conflict.txt", "ours\n", "ours")
        git("merge", "other", cwd=repo.work, check=False)
        git("checkout", "--ours", "conflict.txt", cwd=repo.work)
        git("add", "conflict.txt", cwd=repo.work)
        self.assertEqual(git("status", "--porcelain", cwd=repo.work).stdout, "")

        res = repo.run_land()
        self.assertNotEqual(res.returncode, 0)
        self.assertIn("unfinished merge", res.stderr)

    def test_rejects_unfinished_cherry_pick_resolved_to_ours(self) -> None:
        repo = TempRepo(self.tmp)
        git("switch", "-c", "other", cwd=repo.work)
        other_sha = repo.commit_file("conflict.txt", "other\n", "other")
        git("switch", "main", cwd=repo.work)
        repo.commit_file("conflict.txt", "ours\n", "ours")
        git("cherry-pick", other_sha, cwd=repo.work, check=False)
        git("checkout", "--ours", "conflict.txt", cwd=repo.work)
        git("add", "conflict.txt", cwd=repo.work)
        self.assertEqual(git("status", "--porcelain", cwd=repo.work).stdout, "")

        res = repo.run_land()
        self.assertNotEqual(res.returncode, 0)
        self.assertIn("unfinished cherry-pick", res.stderr)

    def test_rejects_unfinished_revert_resolved_to_ours(self) -> None:
        repo = TempRepo(self.tmp)
        first = repo.commit_file("conflict.txt", "v1\n", "v1")
        repo.commit_file("conflict.txt", "v2\n", "v2")
        git("revert", first, cwd=repo.work, check=False)
        git("checkout", "--ours", "conflict.txt", cwd=repo.work)
        git("add", "conflict.txt", cwd=repo.work)
        self.assertEqual(git("status", "--porcelain", cwd=repo.work).stdout, "")

        res = repo.run_land()
        self.assertNotEqual(res.returncode, 0)
        self.assertIn("unfinished revert", res.stderr)

    def test_main_up_to_date_rejected(self) -> None:
        repo = TempRepo(self.tmp)
        res = repo.run_land()
        self.assertNotEqual(res.returncode, 0)
        self.assertIn("already up to date", res.stderr)

    def test_main_behind_origin_suggests_pull(self) -> None:
        repo = TempRepo(self.tmp)
        before = repo.rev_parse("refs/heads/main")
        repo.push_from_other_clone("remote.txt", "r\n", "remote commit")

        res = repo.run_land()
        self.assertNotEqual(res.returncode, 0)
        self.assertIn("behind origin/main", res.stderr)
        self.assertEqual(repo.rev_parse("refs/heads/main"), before)

    def test_main_diverged_rejected(self) -> None:
        repo = TempRepo(self.tmp)
        repo.commit_file("local.txt", "l\n", "local commit")
        repo.push_from_other_clone("remote.txt", "r\n", "remote commit")

        res = repo.run_land()
        self.assertNotEqual(res.returncode, 0)
        self.assertIn("diverged", res.stderr)

    def test_land_main_direct_commit(self) -> None:
        repo = TempRepo(self.tmp)
        sha = repo.commit_file("a.txt", "a\n", "direct commit")

        res = repo.run_land()
        self.assertEqual(res.returncode, 0, res.stderr)
        self.assertEqual(repo.rev_parse("refs/heads/main"), sha)
        self.assertEqual(repo.rev_parse("refs/remotes/origin/main"), sha)

    def test_land_branch_fast_forwards_when_main_has_not_moved(self) -> None:
        repo = TempRepo(self.tmp)
        git("switch", "-c", "feat", cwd=repo.work)
        repo.commit_file("feat.txt", "f1\n", "feat 1")
        tip = repo.commit_file("feat.txt", "f2\n", "feat 2")

        res = repo.run_land()
        self.assertEqual(res.returncode, 0, res.stderr)
        self.assertEqual(repo.origin_main(), tip)
        self.assertEqual(repo.rev_parse("refs/heads/main"), tip)
        self.assertEqual(repo.current_branch(), "main")

    def test_land_branch_merges_when_main_has_moved(self) -> None:
        repo = TempRepo(self.tmp)
        git("switch", "-c", "feat", cwd=repo.work)
        repo.commit_file("feat.txt", "f\n", "feat commit")
        repo.push_from_other_clone("other.txt", "o\n", "main moved")

        res = repo.run_land()
        self.assertEqual(res.returncode, 0, res.stderr)
        self.assertEqual(
            repo.origin_subjects("--first-parent"), ["Merge branch 'feat'", "main moved", "init"]
        )
        self.assertIn("feat commit", repo.origin_subjects())

    def test_land_branch_with_backmerge_preserves_first_parent(self) -> None:
        repo = TempRepo(self.tmp)
        git("switch", "-c", "feat", cwd=repo.work)
        repo.commit_file("feat.txt", "feat1\n", "feat 1")
        repo.push_from_other_clone("main1.txt", "m1\n", "main 1")
        git("fetch", "origin", "main", cwd=repo.work)
        git("merge", "--no-edit", "refs/remotes/origin/main", cwd=repo.work)
        repo.commit_file("feat.txt", "feat1\nfeat2\n", "feat 2")

        res = repo.run_land()
        self.assertEqual(res.returncode, 0, res.stderr)
        self.assertEqual(repo.current_branch(), "main")
        self.assertEqual(
            repo.rev_parse("refs/heads/main"),
            repo.rev_parse("refs/remotes/origin/main"),
        )
        first_parents = git(
            "log", "--first-parent", "--format=%s", "refs/heads/main", cwd=repo.work
        ).stdout.splitlines()
        self.assertEqual(first_parents[0], "Merge branch 'feat'")
        self.assertIn("main 1", first_parents)
        self.assertNotIn("feat 1", first_parents)

    def test_land_branch_bootstrap_when_main_lacks_land_script(self) -> None:
        repo = TempRepo(self.tmp, include_land_script=False)
        git("switch", "-c", "add-land", cwd=repo.work)
        repo.install_land_script(repo.work)
        git("add", "scripts/land.py", cwd=repo.work)
        git("commit", "-m", "add land script", cwd=repo.work)

        # Run the recipe from the real Makefile. The gauntlet is still the fake one,
        # because land.py runs `make pre-commit` in the temporary repository.
        res = run(
            "make", "-f", str(REPO_ROOT / "Makefile"), "-C", str(repo.work), "land",
            cwd=repo.work, check=False,
        )  # fmt: skip
        self.assertEqual(res.returncode, 0, res.stderr)
        self.assertEqual(repo.current_branch(), "main")
        self.assertTrue((repo.work / "scripts" / "land.py").exists())
        self.assertEqual(
            repo.rev_parse("refs/heads/main"),
            repo.rev_parse("refs/remotes/origin/main"),
        )

    def test_land_branch_from_branch_only_subdirectory(self) -> None:
        repo = TempRepo(self.tmp)
        git("switch", "-c", "subdir-feat", cwd=repo.work)
        repo.commit_file("newdir/file.txt", "hello\n", "add newdir")

        res = repo.run_land(
            cwd=repo.work / "newdir",
            script=repo.work / "scripts" / "land.py",
        )
        self.assertEqual(res.returncode, 0, res.stderr)
        self.assertEqual(repo.current_branch(), "main")
        self.assertTrue((repo.work / "newdir" / "file.txt").exists())

    def test_land_branch_single_branch_clone_fetches_origin_main(self) -> None:
        repo = TempRepo(self.tmp)
        git("switch", "-c", "feat", cwd=repo.work)
        repo.commit_file("feat.txt", "f\n", "feat commit")
        git("push", "-u", "origin", "feat", cwd=repo.work)
        remote_main = repo.push_from_other_clone("main2.txt", "m2\n", "main 2")

        single = self.tmp / "single"
        run(
            "git",
            "clone",
            "--single-branch",
            "--branch",
            "feat",
            str(repo.origin),
            str(single),
            cwd=self.tmp,
        )
        repo.configure_identity(single)
        git("branch", "main", remote_main, cwd=single)
        # Ensure origin/main does not exist prior to landing.
        self.assertNotEqual(
            git("show-ref", "--verify", "--quiet", "refs/remotes/origin/main", cwd=single, check=False).returncode,
            0,
        )

        res = repo.run_land(cwd=single, script=single / "scripts" / "land.py")
        self.assertEqual(res.returncode, 0, res.stderr)
        self.assertEqual(repo.current_branch(single), "main")
        origin_head = run("git", "rev-parse", "refs/heads/main", cwd=repo.origin).stdout.strip()
        self.assertEqual(repo.rev_parse("refs/heads/main", repo=single), origin_head)

    def test_land_branch_rejects_missing_local_main(self) -> None:
        repo = TempRepo(self.tmp)
        git("switch", "-c", "feat", cwd=repo.work)
        repo.commit_file("feat.txt", "f\n", "feat")
        git("branch", "-D", "main", cwd=repo.work)

        res = repo.run_land()
        self.assertNotEqual(res.returncode, 0)
        self.assertIn("local branch 'main' does not exist", res.stderr)
        self.assertEqual(repo.current_branch(), "feat")

    def test_land_branch_rejects_unpushed_commits_on_local_main(self) -> None:
        repo = TempRepo(self.tmp)
        repo.commit_file("unpushed.txt", "u\n", "unpushed on main")
        git("switch", "-c", "feat", "refs/remotes/origin/main", cwd=repo.work)
        repo.commit_file("feat.txt", "f\n", "feat")

        res = repo.run_land()
        self.assertNotEqual(res.returncode, 0)
        self.assertIn("unpushed commits", res.stderr)
        self.assertIn("unpushed on main", res.stderr)
        self.assertEqual(repo.current_branch(), "feat")

    def test_land_branch_rejects_already_merged(self) -> None:
        repo = TempRepo(self.tmp)
        git("switch", "-c", "feat", cwd=repo.work)
        res = repo.run_land()
        self.assertNotEqual(res.returncode, 0)
        self.assertIn("already contains 'feat'", res.stderr)

    def test_land_branch_conflict_aborts_and_returns_to_branch(self) -> None:
        repo = TempRepo(self.tmp)
        git("switch", "-c", "feat", cwd=repo.work)
        repo.commit_file("shared.txt", "branch version\n", "branch edit")
        origin_before = repo.push_from_other_clone("shared.txt", "main version\n", "main edit")

        res = repo.run_land()
        self.assertNotEqual(res.returncode, 0)
        self.assertIn("could not merge 'feat'", res.stderr)
        self.assertEqual(repo.current_branch(), "feat")
        self.assertNotEqual(
            git("rev-parse", "--quiet", "--verify", "MERGE_HEAD", cwd=repo.work, check=False).returncode,
            0,
        )
        self.assertEqual(
            run("git", "rev-parse", "refs/heads/main", cwd=repo.origin).stdout.strip(),
            origin_before,
        )

        # Follow the advice in the error, then land again.
        git("merge", "origin/main", cwd=repo.work, check=False)
        repo.commit_file("shared.txt", "both versions\n", "resolve conflict")
        res = repo.run_land()
        self.assertEqual(res.returncode, 0, res.stderr)
        self.assertEqual(
            repo.origin_subjects("--first-parent"), ["Merge branch 'feat'", "main edit", "init"]
        )

    def test_land_branch_gauntlet_failure_returns_and_leaves_main_unmoved(self) -> None:
        repo = TempRepo(self.tmp)
        main_before = repo.rev_parse("refs/heads/main")
        git("switch", "-c", "feat", cwd=repo.work)
        repo.set_gauntlet("exit 1")
        git("add", "Makefile", cwd=repo.work)
        git("commit", "-m", "break gauntlet", cwd=repo.work)

        res = repo.run_land()
        self.assertNotEqual(res.returncode, 0)
        self.assertIn("make pre-commit failed", res.stderr)
        self.assertEqual(repo.current_branch(), "feat")
        self.assertEqual(repo.rev_parse("refs/heads/main"), main_before)
        self.assertEqual(repo.origin_main(), main_before)

        repo.set_gauntlet("@echo GAUNTLET_OK")
        git("commit", "-am", "fix gauntlet", cwd=repo.work)
        res = repo.run_land()
        self.assertEqual(res.returncode, 0, res.stderr)
        self.assertIn("fix gauntlet", repo.origin_subjects())

    def test_land_branch_gauntlet_dirty_file_carried_back_to_branch(self) -> None:
        repo = TempRepo(self.tmp)
        main_before = repo.rev_parse("refs/heads/main")
        git("switch", "-c", "feat", cwd=repo.work)
        repo.set_gauntlet("echo generated > generated.lock")
        git("add", "Makefile", cwd=repo.work)
        git("commit", "-m", "gauntlet writes untracked file", cwd=repo.work)

        res = repo.run_land()
        self.assertNotEqual(res.returncode, 0)
        self.assertIn("Commit the changes on 'feat'", res.stderr)
        self.assertEqual(repo.current_branch(), "feat")
        self.assertTrue((repo.work / "generated.lock").exists())
        self.assertEqual(repo.rev_parse("refs/remotes/origin/main"), main_before)

    def test_land_branch_gauntlet_dirty_file_conflicting_with_branch_warns_detached(self) -> None:
        repo = TempRepo(self.tmp)
        repo.commit_file("Cargo.lock", "v1\n", "v1 lock")
        git("push", "origin", "main", cwd=repo.work)

        git("switch", "-c", "feat", cwd=repo.work)
        repo.set_gauntlet("echo v3 > Cargo.lock")
        git("add", "Makefile", cwd=repo.work)
        git("commit", "-m", "gauntlet rewrites lock", cwd=repo.work)

        # origin/main also modifies Cargo.lock so git switch feat refuses to overwrite it.
        repo.push_from_other_clone("Cargo.lock", "v2\n", "v2 lock")

        res = repo.run_land()
        self.assertNotEqual(res.returncode, 0)
        self.assertIn("could not carry them back to 'feat'", res.stderr)
        self.assertNotIn("Commit the changes on 'feat'", res.stderr)
        self.assertEqual(repo.current_branch(), "")

    def test_land_branch_from_secondary_worktree_leaves_main_worktree_alone(self) -> None:
        repo = TempRepo(self.tmp)
        main_before = repo.rev_parse("refs/heads/main")
        wt = self.tmp / "wt-feat"
        git("worktree", "add", "-b", "wt-feat", str(wt), "main", cwd=repo.work)
        repo.commit_file("wt.txt", "wt\n", "wt commit", repo=wt)
        git("push", "origin", "wt-feat", cwd=wt)

        res = repo.run_land(cwd=wt, script=wt / "scripts" / "land.py")
        self.assertEqual(res.returncode, 0, res.stderr)
        # Secondary worktree returned to wt-feat; primary main worktree untouched.
        self.assertEqual(repo.current_branch(wt), "wt-feat")
        self.assertTrue(repo.has_branch("wt-feat", repo=repo.origin))
        self.assertEqual(repo.rev_parse("refs/heads/main", repo=repo.work), main_before)
        self.assertIn("git pull --ff-only", res.stdout)
        origin_head = run("git", "rev-parse", "refs/heads/main", cwd=repo.origin).stdout.strip()
        self.assertNotEqual(origin_head, main_before)

    def test_land_branch_handles_prunable_main_worktree(self) -> None:
        repo = TempRepo(self.tmp)
        git("switch", "-c", "feat", cwd=repo.work)
        repo.commit_file("feat.txt", "f\n", "feat")

        # Check out main in a secondary worktree and delete its directory without pruning.
        gone = self.tmp / "gone-main-wt"
        git("worktree", "add", str(gone), "main", cwd=repo.work)
        shutil.rmtree(gone)

        res = repo.run_land()
        self.assertEqual(res.returncode, 0, res.stderr)
        self.assertEqual(repo.current_branch(), "feat")
        self.assertIn("git worktree prune", res.stdout)
        origin_head = run("git", "rev-parse", "refs/heads/main", cwd=repo.origin).stdout.strip()
        self.assertEqual(
            run("git", "log", "-n", "1", "--format=%s", origin_head, cwd=repo.origin).stdout.strip(),
            "feat",
        )

    def test_land_branch_push_rejected_by_concurrent_push_returns_to_branch(self) -> None:
        repo = TempRepo(self.tmp)
        main_before = repo.rev_parse("refs/heads/main")
        other = self.tmp / "racer"
        run("git", "clone", str(repo.origin), str(other), cwd=self.tmp)
        repo.configure_identity(other)
        racer_sha = repo.commit_file("race.txt", "race\n", "concurrent push", repo=other)

        git("switch", "-c", "feat", cwd=repo.work)
        # During the gauntlet, simulate someone else pushing to origin/main.
        # The second push has nothing to send, so landing again succeeds.
        repo.set_gauntlet(f"git -C {other} push origin main")
        git("add", "Makefile", cwd=repo.work)
        git("commit", "-m", "feat racing with origin", cwd=repo.work)

        res = repo.run_land()
        self.assertNotEqual(res.returncode, 0)
        self.assertEqual(repo.current_branch(), "feat")
        self.assertEqual(repo.rev_parse("refs/heads/main"), main_before)
        self.assertEqual(
            run("git", "rev-parse", "refs/heads/main", cwd=repo.origin).stdout.strip(),
            racer_sha,
        )
        # Git's own hint says to run `git pull`, which is wrong here.
        self.assertIn("run 'make land' again", res.stderr)

        res = repo.run_land()
        self.assertEqual(res.returncode, 0, res.stderr)
        self.assertEqual(
            repo.origin_subjects("--first-parent"),
            ["Merge branch 'feat'", "concurrent push", "init"],
        )

    def test_land_main_gauntlet_failure_pushes_nothing(self) -> None:
        repo = TempRepo(self.tmp)
        origin_before = repo.origin_main()
        repo.set_gauntlet("exit 1")
        git("commit", "-am", "break gauntlet", cwd=repo.work)

        res = repo.run_land()
        self.assertNotEqual(res.returncode, 0)
        self.assertIn("make pre-commit failed", res.stderr)
        self.assertEqual(repo.origin_main(), origin_before)

    def test_land_main_gauntlet_dirty_file_pushes_nothing(self) -> None:
        repo = TempRepo(self.tmp)
        origin_before = repo.origin_main()
        repo.set_gauntlet("echo generated > generated.lock")
        git("commit", "-am", "gauntlet writes a file", cwd=repo.work)

        res = repo.run_land()
        self.assertNotEqual(res.returncode, 0)
        self.assertIn("make pre-commit changed files", res.stderr)
        self.assertEqual(repo.origin_main(), origin_before)

    def test_land_main_rejects_origin_merged_into_main(self) -> None:
        """After `git pull` on a diverged main, its first parent is the local commit."""
        repo = TempRepo(self.tmp)
        repo.commit_file("local.txt", "l\n", "local commit")
        origin_before = repo.push_from_other_clone("remote.txt", "r\n", "remote commit")
        git("pull", "--no-rebase", "--no-edit", cwd=repo.work)

        res = repo.run_land()
        self.assertNotEqual(res.returncode, 0)
        self.assertIn("git reset --hard origin/main", res.stderr)
        self.assertEqual(repo.origin_main(), origin_before)

        # Follow the advice in the error, then land again.
        git("branch", "moved", cwd=repo.work)
        git("reset", "--hard", "origin/main", cwd=repo.work)
        git("switch", "moved", cwd=repo.work)
        res = repo.run_land()
        self.assertEqual(res.returncode, 0, res.stderr)
        self.assertEqual(
            repo.origin_subjects("--first-parent"),
            ["Merge branch 'moved'", "remote commit", "init"],
        )

    def test_land_main_rejects_commit_made_during_gauntlet(self) -> None:
        repo = TempRepo(self.tmp)
        origin_before = repo.origin_main()
        repo.set_gauntlet("git commit --allow-empty -m untested")
        git("commit", "-am", "tested", cwd=repo.work)

        res = repo.run_land()
        self.assertNotEqual(res.returncode, 0)
        self.assertIn("HEAD moved", res.stderr)
        self.assertEqual(repo.origin_main(), origin_before)

    def test_land_branch_rejects_commit_made_during_gauntlet(self) -> None:
        for landing, branch_after in (("fast-forward", "feat"), ("merge", "")):
            with self.subTest(landing), tempfile.TemporaryDirectory() as tmp:
                repo = TempRepo(Path(tmp))
                git("switch", "-c", "feat", cwd=repo.work)
                repo.set_gauntlet("git commit --allow-empty -m untested")
                git("commit", "-am", "tested", cwd=repo.work)
                if landing == "merge":
                    repo.push_from_other_clone("other.txt", "o\n", "main moved")
                origin_before = repo.origin_main()

                res = repo.run_land()
                self.assertNotEqual(res.returncode, 0)
                self.assertIn("HEAD moved", res.stderr)
                self.assertEqual(repo.origin_main(), origin_before)
                # land.py must stay on the new commit. After a merge it is on no
                # branch, so switching back to feat would lose it.
                self.assertEqual(repo.current_branch(), branch_after)
                self.assertEqual(
                    git("log", "-1", "--format=%s", cwd=repo.work).stdout.strip(), "untested"
                )

    def test_land_branch_rejects_branch_switch_during_gauntlet(self) -> None:
        """Someone sharing this checkout switches branches while the gauntlet runs."""
        repo = TempRepo(self.tmp)
        origin_before = repo.origin_main()
        git("switch", "-c", "other", cwd=repo.work)
        repo.commit_file("other.txt", "o\n", "unfinished work")

        for name, gauntlet in (
            ("passes", "git switch other"),
            ("fails", "git switch other && exit 1"),
        ):
            with self.subTest(gauntlet=name):
                git("switch", "-c", f"feat-{name}", "main", cwd=repo.work)
                repo.set_gauntlet(gauntlet)
                git("commit", "-am", "feat", cwd=repo.work)

                res = repo.run_land()
                self.assertNotEqual(res.returncode, 0)
                self.assertIn("HEAD moved", res.stderr)
                self.assertEqual(repo.origin_main(), origin_before)
                self.assertEqual(repo.current_branch(), "other")

    def test_land_branch_ignores_tag_with_same_name(self) -> None:
        repo = TempRepo(self.tmp)
        git("switch", "-c", "feat", cwd=repo.work)
        git("tag", "feat", cwd=repo.work)
        repo.commit_file("feat.txt", "f\n", "newest commit")

        res = repo.run_land()
        self.assertEqual(res.returncode, 0, res.stderr)
        self.assertIn("newest commit", repo.origin_subjects())
        self.assertFalse(repo.has_branch("feat"))
        self.assertEqual(git("tag", cwd=repo.work).stdout.strip(), "feat")

    def test_cleanup_deletes_branch_that_was_never_pushed(self) -> None:
        """The branch tracks origin/main, so following its upstream would delete main."""
        repo = TempRepo(self.tmp)
        git("switch", "-c", "feat", "--track", "origin/main", cwd=repo.work)
        repo.commit_file("feat.txt", "f\n", "feat commit")
        # land.py must not take this for feat on origin, although ls-remote lists
        # it when asked for refs/heads/feat.
        git("push", "origin", "HEAD:refs/original/refs/heads/feat", cwd=repo.work)

        res = repo.run_land()
        self.assertEqual(res.returncode, 0, res.stderr)
        self.assertFalse(repo.has_branch("feat"))
        self.assertNotIn("Kept", res.stdout)
        self.assertIn("feat commit", repo.origin_subjects())
        config = git("config", "--get-regexp", r"^branch\.feat\.", cwd=repo.work, check=False)
        self.assertEqual(config.stdout, "")

    def test_cleanup_deletes_pushed_branch_on_origin(self) -> None:
        repo = TempRepo(self.tmp)
        git("switch", "-c", "feat", cwd=repo.work)
        repo.commit_file("feat.txt", "f\n", "feat commit")
        git("push", "-u", "origin", "feat", cwd=repo.work)
        # The copy on origin may be behind, as long as everything on it landed.
        repo.commit_file("feat.txt", "f2\n", "not pushed to feat")

        res = repo.run_land()
        self.assertEqual(res.returncode, 0, res.stderr)
        self.assertFalse(repo.has_branch("feat"))
        self.assertFalse(repo.has_branch("feat", repo=repo.origin))
        self.assertTrue(repo.has_branch("main", repo=repo.origin))

    def test_cleanup_keeps_origin_branch_with_work_that_did_not_land(self) -> None:
        for fetched in (False, True):
            with self.subTest(fetched=fetched), tempfile.TemporaryDirectory() as tmp:
                repo = TempRepo(Path(tmp))
                git("switch", "-c", "feat", cwd=repo.work)
                repo.commit_file("feat.txt", "f\n", "feat commit")
                git("push", "origin", "feat", cwd=repo.work)
                other = Path(tmp) / "other"
                run("git", "clone", "-b", "feat", str(repo.origin), str(other), cwd=repo.tmp)
                repo.configure_identity(other)
                newer = repo.commit_file("more.txt", "m\n", "more work", repo=other)
                git("push", "origin", "feat", cwd=other)
                if fetched:
                    git("fetch", "origin", cwd=repo.work)

                res = repo.run_land()
                self.assertEqual(res.returncode, 0, res.stderr)
                self.assertIn("Kept 'feat' on origin", res.stdout)
                self.assertEqual(repo.rev_parse("refs/heads/feat", repo=repo.origin), newer)

    def test_cleanup_keeps_origin_branch_that_moves_at_the_last_moment(self) -> None:
        """Someone pushes to the branch after land.py has checked what is on it."""
        for moment in ("before the delete starts", "during the delete"):
            with self.subTest(moment), tempfile.TemporaryDirectory() as tmp:
                repo = TempRepo(Path(tmp))
                git("switch", "-c", "feat", cwd=repo.work)
                repo.commit_file("feat.txt", "f\n", "feat commit")
                git("push", "origin", "feat", cwd=repo.work)
                other = Path(tmp) / "other"
                run("git", "clone", "-b", "feat", str(repo.origin), str(other), cwd=repo.tmp)
                repo.configure_identity(other)
                newer = repo.commit_file("more.txt", "m\n", "more work", repo=other)
                push_newer = f"(cd {other} && env -u GIT_DIR {GIT_BIN}/git push origin feat)"

                bin_dir = Path(tmp) / "bin"
                bin_dir.mkdir()
                if moment == "during the delete":
                    # Git runs this hook once it has read the branch from origin.
                    script = repo.work / ".git" / "hooks" / "pre-push"
                    script.parent.mkdir(exist_ok=True)
                    body = f"if grep -q '^(delete)'; then {push_newer}; fi\n"
                else:
                    # A fake git, which pushes just before it runs the delete. It also
                    # fetches, as an editor might, which updates origin/feat here.
                    script = bin_dir / "git"
                    body = (
                        f'case "$*" in *" :refs/heads/feat") {push_newer}; {GIT_BIN}/git fetch origin ;; esac\n'
                        f'exec {GIT_BIN}/git "$@"\n'
                    )
                script.write_text(f"#!/bin/sh\n{body}", encoding="utf-8")
                script.chmod(0o755)

                with mock.patch.dict(ENV, PATH=f"{bin_dir}{os.pathsep}{ENV['PATH']}"):
                    res = repo.run_land()
                self.assertEqual(res.returncode, 0, res.stderr)
                self.assertIn("Kept 'feat' on origin", res.stdout)
                self.assertEqual(repo.rev_parse("refs/heads/feat", repo=repo.origin), newer)

    def test_cleanup_keeps_local_branch_that_moved_during_gauntlet(self) -> None:
        repo = TempRepo(self.tmp)
        git("switch", "-c", "feat", cwd=repo.work)
        repo.set_gauntlet(
            "git update-ref refs/heads/feat $(git commit-tree -p feat -m newer feat:)"
        )
        git("commit", "-am", "feat commit", cwd=repo.work)
        git("push", "origin", "feat", cwd=repo.work)
        # Main has moved, so this landing needs a merge on a detached HEAD.
        repo.push_from_other_clone("other.txt", "o\n", "main moved")

        res = repo.run_land()
        self.assertEqual(res.returncode, 0, res.stderr)
        self.assertIn("Kept local branch 'feat'", res.stdout)
        self.assertEqual(
            git("log", "-1", "--format=%s", "feat", cwd=repo.work).stdout.strip(), "newer"
        )
        self.assertNotIn("newer", repo.origin_subjects())
        self.assertTrue(repo.has_branch("feat", repo=repo.origin))

    def test_cleanup_keeps_branch_in_use_by_another_worktree(self) -> None:
        repo = TempRepo(self.tmp)
        git("switch", "-c", "feat", cwd=repo.work)
        repo.set_gauntlet(f"git worktree add {self.tmp / 'wt'} feat")
        git("commit", "-am", "feat commit", cwd=repo.work)
        # Main has moved, so this landing needs a merge on a detached HEAD.
        repo.push_from_other_clone("other.txt", "o\n", "main moved")

        res = repo.run_land()
        self.assertEqual(res.returncode, 0, res.stderr)
        self.assertIn("Kept local branch 'feat'", res.stdout)
        self.assertTrue(repo.has_branch("feat"))

    def test_cleanup_failure_on_origin_does_not_fail_the_landing(self) -> None:
        for name, gauntlet in (
            ("delete refused", "git -C {origin} config receive.denyDeletes true"),
            ("lookup fails", "git remote set-url --push origin {origin} && git remote set-url origin /missing"),
        ):
            with self.subTest(name), tempfile.TemporaryDirectory() as tmp:
                repo = TempRepo(Path(tmp))
                git("switch", "-c", "feat", cwd=repo.work)
                repo.set_gauntlet(gauntlet.format(origin=repo.origin))
                git("commit", "-am", "feat commit", cwd=repo.work)
                git("push", "origin", "feat", cwd=repo.work)

                res = repo.run_land()
                self.assertEqual(res.returncode, 0, res.stderr)
                self.assertIn("Kept 'feat' on origin", res.stdout)
                self.assertIn("feat commit", repo.origin_subjects())
                self.assertTrue(repo.has_branch("feat", repo=repo.origin))

    def test_land_branch_fetch_failure_stays_on_branch(self) -> None:
        repo = TempRepo(self.tmp)
        git("switch", "-c", "feat", cwd=repo.work)
        repo.commit_file("feat.txt", "f\n", "feat commit")
        # Pushing still works, so this fails only if the fetch result is checked.
        git("remote", "set-url", "--push", "origin", str(repo.origin), cwd=repo.work)
        git("remote", "set-url", "origin", str(self.tmp / "missing.git"), cwd=repo.work)

        res = repo.run_land()
        self.assertNotEqual(res.returncode, 0)
        self.assertEqual(repo.current_branch(), "feat")
        self.assertNotIn("feat commit", repo.origin_subjects())

        git("remote", "set-url", "origin", str(repo.origin), cwd=repo.work)
        res = repo.run_land()
        self.assertEqual(res.returncode, 0, res.stderr)
        self.assertIn("feat commit", repo.origin_subjects())

    def test_land_branch_reports_failure_after_push(self) -> None:
        repo = TempRepo(self.tmp)
        git("switch", "-c", "feat", cwd=repo.work)
        # Local main gets a commit during the gauntlet, so it can't fast-forward.
        repo.set_gauntlet(
            "git update-ref refs/heads/main $(git commit-tree -p main -m racer main:)"
        )
        git("commit", "-am", "feat commit", cwd=repo.work)

        res = repo.run_land()
        self.assertNotEqual(res.returncode, 0)
        self.assertIn("ALREADY pushed", res.stderr)
        self.assertIn("feat commit", repo.origin_subjects())

    def test_land_branch_interrupted_returns_to_branch(self) -> None:
        for sig in (signal.SIGINT, signal.SIGTERM, signal.SIGHUP):
            with self.subTest(signal=sig.name), tempfile.TemporaryDirectory() as tmp:
                repo = TempRepo(Path(tmp))
                started = Path(tmp) / "started"
                git("switch", "-c", "feat", cwd=repo.work)
                repo.set_gauntlet(f"touch {started} && sleep 30")
                git("commit", "-am", "slow gauntlet", cwd=repo.work)
                # Main has moved, so this landing needs a merge on a detached HEAD.
                origin_before = repo.push_from_other_clone("other.txt", "o\n", "main moved")

                # Signal the whole process group, as a terminal does.
                proc = subprocess.Popen(
                    (sys.executable, "scripts/land.py"),
                    cwd=repo.work,
                    env=ENV,
                    stdout=subprocess.DEVNULL,
                    stderr=subprocess.DEVNULL,
                    start_new_session=True,
                    # Make sure the signal isn't ignored, because land.py would then
                    # ignore it too. Background jobs can start with SIGINT ignored.
                    preexec_fn=lambda: signal.signal(sig, signal.SIG_DFL),
                )
                deadline = time.monotonic() + 20
                while not started.exists() and time.monotonic() < deadline:
                    time.sleep(0.05)
                self.assertTrue(started.exists(), "gauntlet did not start")
                self.assertEqual(repo.current_branch(), "")
                os.killpg(proc.pid, sig)

                self.assertEqual(proc.wait(timeout=20), 128 + sig)
                self.assertEqual(repo.current_branch(), "feat")
                self.assertEqual(repo.origin_main(), origin_before)


if __name__ == "__main__":
    import pytest

    raise SystemExit(pytest.main([__file__, "-n", "auto", *sys.argv[1:]]))
