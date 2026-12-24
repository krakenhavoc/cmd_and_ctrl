#!/usr/bin/env python3
"""Move measurement sections out of docs/bot-testing.md (#7515).

Each `## ` section that is not in KEEP becomes one file in
docs/bot-measurements/, named <issue>-<slug>.md.

  scripts/split-bot-measurements.py
      Split the working copy of docs/bot-testing.md. This is how the page
      was first split; it does nothing once only KEEP sections are left.

  scripts/split-bot-measurements.py --from <rev>
      For a branch that still adds to bot-testing.md. Merge develop, take
      develop's bot-testing.md, then run this with the branch's last commit
      before the merge. It writes a file for each section the branch added
      or changed since it left develop, and leaves everything else alone. A
      section that both sides changed is reported, not written.
"""

import argparse
import os
import re
import subprocess
import sys

PAGE = "docs/bot-testing.md"
OUT = "docs/bot-measurements"
KEEP = {
    "boteval commands",
    "Adding a switch, a miss or a measurement",
    "Strength against the pinned baseline (#3615, S75)",
    "Test knobs",
}


def git(*args):
    return subprocess.run(["git", *args], check=True, capture_output=True, text=True).stdout


def anchor(title):
    """GitHub's heading id: lower case, punctuation dropped, spaces to hyphens."""
    title = re.sub(r"\[([^\]]*)\]\([^)]*\)", r"\1", title)
    return re.sub(r"[^\w\- ]", "", title.lower()).replace(" ", "-")


def split(text):
    """The text before the first `## `, then a (title, body) pair per section."""
    parts, title, buf, fenced = [], None, [], False
    for line in text.splitlines(keepends=True):
        if line.lstrip().startswith("```"):
            fenced = not fenced
        if line.startswith("## ") and not fenced:
            parts.append((title, "".join(buf)))
            title, buf = line[3:].strip(), []
        else:
            buf.append(line)
    parts.append((title, "".join(buf)))
    return parts[0][1], parts[1:]


def file_names(sections):
    """A file name per section, in order. A repeated heading gets -2."""
    names, used = [], set()
    for title, _ in sections:
        if title in KEEP:
            names.append(None)
            continue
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
        names.append(name + ".md")
    return names


def headings(body):
    fenced = False
    for line in body.splitlines():
        if line.lstrip().startswith("```"):
            fenced = not fenced
        m = re.match(r"#{3,} (.*)", line)
        if m and not fenced:
            yield m.group(1).strip()


def anchor_targets(sections, names):
    """Where each heading id of the old page lives now: (file or None, id)."""
    targets, seen = {}, {}
    for (title, body), name in zip(sections, names):
        for i, heading in enumerate([title, *headings(body)]):
            a = anchor(heading)
            n = seen.get(a, 0)
            seen[a] = n + 1
            targets[f"{a}-{n}" if n else a] = (name, "" if i == 0 and name else a)
    return targets


def relink(text, targets, here):
    """Point links at the new places. here is the file name, None for the page."""

    def sub(m):
        path, frag = m.group(1), m.group(2) or ""
        if path in ("", "bot-testing.md") and frag:
            if frag not in targets:
                return m.group(0) if here is None else f"](../bot-testing.md#{frag})"
            name, a = targets[frag]
            tail = f"#{a}" if a else ""
            if name == here:
                return f"](#{frag})"
            if here is None:
                return f"](bot-measurements/{name}{tail})"
            return f"](../bot-testing.md{tail})" if name is None else f"]({name}{tail})"
        if here is None or not path:
            return m.group(0)
        tail = f"#{frag}" if frag else ""
        if path.startswith("bot-measurements/"):
            return f"]({path.removeprefix('bot-measurements/')}{tail})"
        return f"](../{path}{tail})"

    return re.sub(r"\]\((?![a-z]+:)([^)#\s]*)(?:#([^)\s]*))?\)", sub, text)


def render(title, body, targets, name):
    """A section as a page of its own: every heading one level up."""
    out, fenced = [f"# {title}\n"], False
    for line in body.splitlines(keepends=True):
        if line.lstrip().startswith("```"):
            fenced = not fenced
        out.append(line[1:] if line.startswith("###") and not fenced else line)
    return relink("".join(out).rstrip("\n") + "\n", targets, name)


def blocks(body):
    """A section's text before its first `### `, then a (heading, text) pair per `### `."""
    parts, heading, buf, fenced = [], None, [], False
    for line in body.splitlines(keepends=True):
        if line.lstrip().startswith("```"):
            fenced = not fenced
        if line.startswith("### ") and not fenced:
            parts.append((heading, "".join(buf)))
            heading, buf = line[4:].strip(), []
        buf.append(line)
    parts.append((heading, "".join(buf)))
    return parts


def rehome(sections, old):
    """Give each `### ` part back to the section it was in on the old page.

    A `## ` a branch inserted above an existing `### ` takes that part over.
    """
    names, home = file_names(old), {}
    for name, (_, body) in zip(names, old):
        for heading, _ in blocks(body)[1:]:
            home.setdefault(heading, set()).add(name)
    now = file_names(sections)
    parts, moved = {name: [] for name in now}, set()
    for name, (_, body) in zip(now, sections):
        for heading, text in blocks(body):
            was = home.get(heading, set()) if heading else set()
            to = name
            if len(was) == 1 and name not in was and next(iter(was)) in parts:
                to = next(iter(was))
                moved |= {name, to}
            parts[to].append(text)
    joined = {n: "".join(t.rstrip("\n") + "\n\n" for t in parts[n]) for n in moved}
    return [(title, joined.get(name, body)) for name, (title, body) in zip(now, sections)]


def pages(text, old=None):
    _, sections = split(text)
    if old is not None:
        sections = rehome(sections, split(old)[1])
    names = file_names(sections)
    targets = anchor_targets(sections, names)
    return {
        name: render(title, body, targets, name)
        for (title, body), name in zip(sections, names)
        if name
    }


def write(name, text):
    with open(os.path.join(OUT, name), "w", encoding="utf-8") as f:
        f.write(text)


def split_page():
    with open(PAGE, encoding="utf-8") as f:
        text = f.read()
    head, sections = split(text)
    names = file_names(sections)
    targets = anchor_targets(sections, names)
    for name, page in pages(text).items():
        if os.path.exists(os.path.join(OUT, name)):
            sys.exit(f"{OUT}/{name} already exists; rename the section or the file")
        write(name, page)
    kept = "".join(f"## {t}\n{b}" for (t, b), n in zip(sections, names) if not n)
    with open(PAGE, "w", encoding="utf-8") as f:
        f.write(relink(head + kept, targets, None).rstrip("\n") + "\n")
    print(f"moved {sum(1 for n in names if n)} sections to {OUT}/")


def split_branch(rev, develop):
    base = git("merge-base", develop, rev).strip()
    before = git("show", f"{base}:{PAGE}")
    old = pages(before, before)
    new = pages(git("show", f"{rev}:{PAGE}"), before)
    by_hand = 0
    for name, page in new.items():
        if old.get(name) == page:
            continue
        path, now = os.path.join(OUT, name), None
        if os.path.exists(path):
            with open(path, encoding="utf-8") as f:
                now = f.read()
        if now == page:
            continue
        if now == old.get(name):
            write(name, page)
            print(f"wrote {path}")
        else:
            by_hand += 1
            print(f"changed on both sides, merge by hand: {path}")
    print("Check that develop's sections of bot-testing.md have your edits, if you made any there.")
    return 1 if by_hand else 0


def main():
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument("--from", dest="rev", help="the branch's last commit before it merged develop")
    p.add_argument("--develop", default="origin/develop", help="default: origin/develop")
    a = p.parse_args()
    os.chdir(git("rev-parse", "--show-toplevel").strip())
    if a.rev:
        sys.exit(split_branch(a.rev, a.develop))
    split_page()


if __name__ == "__main__":
    main()
