#!/usr/bin/env python3
"""Carry a branch's edits to the old known-misses.txt over to known-misses/.

The strength suite's known misses were lines in one file; each is now a file
of its own (#7514). A branch cut before that conflicts when it merges develop.
In that merge, run

    scripts/move-known-misses.py --from <branch>

with the branch as it was before the merge (HEAD, while the merge is still
unfinished). It compares the branch's known-misses.txt with the one it was cut
from. A line the branch deleted deletes that position's file; a line it added
or reworded writes it. Then it removes known-misses.txt and stages both.
"""
import argparse
import pathlib
import subprocess
import sys

STRENGTH = "server/internal/aiseat/suite/testdata/strength"
OLD = f"{STRENGTH}/known-misses.txt"


def git(*args, check=True):
    return subprocess.run(["git", *args], check=check, capture_output=True, text=True)


def ledger(rev):
    """The old file at rev: position id to what its line says."""
    shown = git("show", f"{rev}:{OLD}", check=False)
    if shown.returncode != 0:
        sys.exit(f"{rev} has no {OLD}: nothing to move")
    out = {}
    for line in shown.stdout.splitlines():
        line = line.strip()
        if line and not line.startswith("#"):
            name, _, why = line.partition(" ")
            out[name] = why.strip()
    return out


def main():
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("--from", dest="rev", required=True, help="the branch, as it was before the merge")
    parser.add_argument("--onto", default="origin/develop", help="what it is merging (default origin/develop)")
    args = parser.parse_args()

    root = pathlib.Path(git("rev-parse", "--show-toplevel").stdout.strip())
    folder = root / STRENGTH / "known-misses"
    base = ledger(git("merge-base", args.rev, args.onto).stdout.strip())
    branch = ledger(args.rev)

    for name in sorted(base.keys() - branch.keys()):
        path = folder / f"{name}.txt"
        if path.exists():
            path.unlink()
            print(f"deleted  {name}")
        else:
            print(f"gone     {name} (already deleted on {args.onto})")
    for name, why in sorted(branch.items()):
        if base.get(name) == why:
            continue
        path = folder / f"{name}.txt"
        if name in base and not path.exists():
            print(f"CHECK    {name}: reworded here, deleted on {args.onto}; left deleted")
            continue
        if path.exists():
            there = " ".join(path.read_text().split())
            if there not in (why, base.get(name)):
                print(f"CHECK    {name}: {args.onto} says something else; took this branch's text")
        path.write_text(why + "\n")
        print(f"wrote    {name}")

    (root / OLD).unlink(missing_ok=True)
    # Only the ledger: a view beside it may still be conflicted.
    git("-C", str(root), "add", "-A", "--", f"{STRENGTH}/known-misses")
    git("-C", str(root), "rm", "-q", "--cached", "--ignore-unmatch", "--", OLD)


if __name__ == "__main__":
    main()
