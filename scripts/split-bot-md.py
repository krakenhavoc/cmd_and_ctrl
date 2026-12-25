#!/usr/bin/env python3
"""Move the entries of docs/bot.md into one file each.

docs/bot.md was the guide to a bot seat and also the record of how the
heuristic decides, one section per change, in one file that every bot branch
added to. The guide stays. Each entry is now docs/bot/<issue>-<slug>.md.

  scripts/split-bot-md.py
      Split the working copy of docs/bot.md and point every link in the
      repository at the new places. This is how the page was first split; it
      does nothing once the entries are gone from it.

  scripts/split-bot-md.py --carry
      For a branch that still adds to docs/bot.md. Run this when `git merge
      origin/develop` on the branch, or a `git cherry-pick` or `git rebase` of
      its commits onto develop, stops on docs/bot.md. An entry the branch added
      is written as a file; one it changed is merged into its file; the guide is
      merged as git would, and links the branch added are pointed at the new
      places. What it can't merge is reported.
"""

import argparse
import os
import re
import subprocess
import sys
import tempfile

PAGE = "docs/bot.md"
OUT = "docs/bot"

# The `## ` sections that stay in the guide, with everything under them ...
GUIDE = {
    "Adding a bot",
    "The four tiers",
    "The curated decks",
    "Improvisation, and why an undo is free",
    "Show bot reasoning",
    "Decision log",
    "Per-game model spend (#735)",
    "Measuring the bot",
    "Engineering notes",
    "The entries",
}
# ... the ones that keep their opening text and give up each `### ` under it ...
TOPICS = {
    "How the heuristic prices a card",
    "How the heuristic plans a turn",
    "Cashing an edge two turns out (#1409)",
}
# ... and the `### ` parts of the guide that are entries.
ENTRIES = {"What a bot answers when somebody else's card asks (#796 / #568 / #929)"}

POINTER = """\
The entries under this heading are files in [bot/](bot/README.md);
[bot/moved.md](bot/moved.md) lists the older ones in reading order.
"""

# The guide's last section.
INDEX = """\
## The entries

How the bot decides is written up one entry per file in
[bot/](bot/README.md). [bot/known-limitations.md](bot/known-limitations.md) is
what it still gets wrong, and [bot/moved.md](bot/moved.md) lists the entries that
were sections of this page.
"""

MOVED = """\
# Entries moved from bot.md

The sections that were in [`../bot.md`](../bot.md) until #8235, in their order
there, so "above" and "below" in one of them mean earlier and later in this list.
A comment that cites `docs/bot.md "<heading>"` means the entry of that name here.

This list is closed. A new entry is a new file and needs no line here.
"""


def die(msg):
    sys.exit(f"split-bot-md: {msg}")


def git(*args):
    return subprocess.run(["git", *args], check=True, capture_output=True, text=True).stdout


def show(rev, path):
    run = subprocess.run(["git", "show", f"{rev}:{path}"], capture_output=True, text=True)
    return run.stdout if run.returncode == 0 else None


def commit(ref):
    run = subprocess.run(["git", "rev-parse", "--verify", "-q", ref], capture_output=True, text=True)
    return run.stdout.strip()


def anchor(title):
    """GitHub's heading id: lower case, punctuation dropped, spaces to hyphens."""
    title = re.sub(r"\[([^\]]*)\]\([^)]*\)", r"\1", title)
    return re.sub(r"[^\w\- ]", "", title.lower()).replace(" ", "-")


def heads(lines):
    """(index, level, title) of every heading outside a code fence."""
    fenced = False
    for i, line in enumerate(lines):
        if line.lstrip().startswith("```"):
            fenced = not fenced
        m = None if fenced else re.match(r"(#{1,6}) (.*)", line)
        if m:
            yield i, len(m.group(1)), m.group(2).strip()


def file_name(title, used):
    issue = re.search(r"#(\d+)", title)
    slug = anchor(re.sub(r"\s*\([^()]*#\d[^()]*\)?\s*", " ", title).strip())
    slug = re.sub(r"[^a-z0-9]+", "-", slug).strip("-")
    if len(slug) > 60:
        slug = slug[:61].rsplit("-", 1)[0]
    base = f"{issue.group(1)}-{slug}" if issue else slug
    name, n = base, 2
    while name in used:
        name, n = f"{base}-{n}", n + 1
    used.add(name)
    return name + ".md"


class Page:
    """docs/bot.md as it was before the split, and where its parts go."""

    def __init__(self, text):
        self.lines = text.split("\n")
        found = list(heads(self.lines))
        self.parts = []  # (file or None, title, level, first line, end line, section)
        section, cuts, used = "", [], set()
        for i, level, title in found:
            if level == 2:
                section = title
            if level <= 2:
                where = "page" if level == 1 or title in GUIDE | TOPICS else "file"
            elif level == 3 and (section in TOPICS or title in ENTRIES):
                where = "file"
            elif level == 3 and section in GUIDE:
                where = "page"
            else:
                continue
            cuts.append((i, level, title, where, section))
        for k, (i, level, title, where, section) in enumerate(cuts):
            end = cuts[k + 1][0] if k + 1 < len(cuts) else len(self.lines)
            name = file_name(title, used) if where == "file" else None
            self.parts.append((name, title, level, i, end, section))
        self.moved = [p for p in self.parts if p[0]]
        self.targets, seen = {}, {}
        at = {}
        for name, title, level, i, end, section in self.parts:
            for j in range(i, end):
                at[j] = (name, i)
        for i, level, title in found:
            a = anchor(title)
            n = seen.get(a, 0)
            seen[a] = n + 1
            a = f"{a}-{n}" if n else a
            name, first = at.get(i, (None, 0))
            self.targets[a] = (name, "" if name and first == i else a)

    def files(self):
        """path -> text, for the guide and every entry."""
        out, page = {}, []
        for name, title, level, i, end, section in self.parts:
            body = self.lines[i:end]
            if name:
                out[f"{OUT}/{name}"] = self.render(body, level, name)
                if title in ENTRIES:
                    page.append(f"[{title}](bot/{name}) is its own page.\n")
                continue
            text = "\n".join(body).rstrip("\n") + "\n"
            if title in TOPICS:
                text += "\n" + POINTER
            page.append(self.relink(text, None))
        if self.moved:
            page.append(INDEX)
        out[PAGE] = "\n".join(page)
        return out

    def render(self, body, level, name):
        up, body = level - 1, list(body)
        for i, _, _ in list(heads(body)):
            body[i] = body[i][up:]
        return self.relink("\n".join(body).rstrip("\n") + "\n", name)

    def relink(self, text, here):
        """Point the links of a part at the new places. here is its file, None for the guide."""

        def sub(m):
            path, frag = m.group(1), m.group(2) or ""
            if path in ("", "bot.md") and frag:
                name, a = self.targets.get(frag, (None, frag))
                tail = f"#{a}" if a else ""
                if name == here:
                    return f"](#{frag})"
                if here is None:
                    return f"](bot/{name}{tail})"
                return f"](../bot.md{tail})" if name is None else f"]({name}{tail})"
            if here is None or not path or path.startswith("/"):
                return m.group(0)
            return f"](../{path}{'#' + frag if frag else ''})"

        return LINK.sub(sub, text)

    def inbound(self, path, text):
        """Point another file's links into the page at the new places."""
        base = os.path.dirname(path)

        def sub(m):
            rel, frag = m.group(1), m.group(2)
            if not rel or not frag or os.path.normpath(os.path.join(base, rel)) != PAGE:
                return m.group(0)
            name, a = self.targets.get(frag, (None, frag))
            if name is None:
                return m.group(0)
            return f"]({os.path.relpath(f'{OUT}/{name}', base or '.')}{'#' + a if a else ''})"

        def plain(m):
            name, a = self.targets.get(m.group(1), (None, ""))
            return m.group(0) if name is None else f"{OUT}/{name}{'#' + a if a else ''}"

        if path.endswith(".md"):
            text = LINK.sub(sub, text)
        return re.sub(r"(?<![\w./])docs/bot\.md#([A-Za-z0-9_-]+)", plain, text)


LINK = re.compile(r"\]\((?![a-z]+:)([^)#\s]*)(?:#([^)\s]*))?\)")


def write(path, text):
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "w", encoding="utf-8") as f:
        f.write(text)


def read(path):
    try:
        with open(path, encoding="utf-8") as f:
            return f.read()
    except (UnicodeDecodeError, FileNotFoundError, IsADirectoryError):
        return None


def relink_files(page, paths):
    n = 0
    for path in paths:
        if path == PAGE or path.startswith((OUT + "/", "server/internal/aiseat/pinned/")):
            continue
        text = read(path)
        if text is None or "bot.md#" not in text:
            continue
        new = page.inbound(path, text)
        if new != text:
            write(path if os.path.dirname(path) else "./" + path, new)
            n += 1
    return n


def split():
    page = Page(read(PAGE))
    if not page.moved:
        print("docs/bot.md has no entries left to split")
        return 0
    for path, text in page.files().items():
        if path != PAGE and os.path.exists(path):
            die(f"{path} already exists")
        write(path, text)
    out, last = [MOVED], None
    for name, title, level, _, _, section in page.moved:
        group = section if level == 3 else "Other entries"
        if group != last:
            out.append(f"\n## {group}\n\n")
            last = group
        out.append(f"- [{title}]({name})\n")
    write(f"{OUT}/moved.md", "".join(out))
    n = relink_files(page, git("ls-files").splitlines())
    print(f"moved {len(page.moved)} entries to {OUT}/ and updated links in {n} other files")
    return 0


def merge3(ours, base, theirs):
    with tempfile.TemporaryDirectory() as tmp:
        names = []
        for label, text in (("branch", ours), ("base", base), ("develop", theirs)):
            names.append(os.path.join(tmp, label))
            with open(names[-1], "w", encoding="utf-8") as f:
                f.write(text)
        run = subprocess.run(["git", "merge-file", "-p", "-L", "branch", "-L", "base", "-L", "develop", *names],
                             capture_output=True, text=True)
    return run.stdout, run.returncode


def carry():
    # A merge brings develop in; a cherry-pick or a rebase puts one commit of
    # the branch on top of it.
    if merging := commit("MERGE_HEAD"):
        branch, theirs = "HEAD", merging
        base = git("merge-base", branch, theirs).strip()
    elif picked := commit("CHERRY_PICK_HEAD") or commit("REBASE_HEAD"):
        branch, theirs, base = picked, "HEAD", f"{picked}^"
    else:
        die("run this when git merge, cherry-pick or rebase has stopped on docs/bot.md")
    old, ours = Page(show(base, PAGE)), Page(show(branch, PAGE))
    if not old.moved or not ours.moved:
        die("this branch already has the split; resolve docs/bot.md as usual")
    before, after = old.files(), ours.files()
    trouble = []
    for path in sorted(before.keys() | after.keys()):
        was, now, there = before.get(path), after.get(path), show(theirs, path)
        if was == now or now == there:
            if path == PAGE:
                write(path, there)
            continue
        if now is None:
            if there == was:
                os.remove(path)
                print(f"removed {path}")
            elif there is not None:
                trouble.append(f"{path}: the branch removes it or renames its heading, develop changed it")
        elif there is None and was is None:
            write(path, now)
            print(f"added {path}")
        elif there is None:
            write(path, now)
            trouble.append(f"{path}: the branch changes it, develop has no such file")
        elif was is None:
            trouble.append(f"{path}: both sides add it, with different text; develop's is kept")
        else:
            text, clashes = merge3(now, was, there)
            write(path, text)
            print(f"merged {path}")
            if clashes:
                trouble.append(f"{path}: conflicts, marked in the file")
    n = relink_files(ours, git("diff", "--name-only", "--diff-filter=d", base, branch).splitlines())
    if n:
        print(f"updated links in {n} files the branch changed")
    for line in trouble:
        print("BY HAND  " + line)
    if not trouble:
        print(f"done: git add the changed files and {OUT}, then commit or --continue")
    return 1 if trouble else 0


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--carry", action="store_true")
    args = ap.parse_args()
    os.chdir(git("rev-parse", "--show-toplevel").strip())
    return carry() if args.carry else split()


if __name__ == "__main__":
    sys.exit(main())
