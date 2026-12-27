# Bot measurements

One file per measured change, named `<issue>-<slug>.md`: what changed, the
config switch, the table of games (decks, seeds, count, result with its Wilson
interval), the strength-suite count before and after, and why it was kept or
dropped. Say what the games cannot show.

The games themselves are counted in [games-tally.md](games-tally.md): `boteval
arena` and `boteval strength` each add a file to `games-tally/` when they play.
Commit that file with the write-up.

Measurements made before #7515 were sections of
[`../bot-testing.md`](../bot-testing.md). [moved.md](moved.md) lists them in their
old order. Don't add to that list or to `bot-testing.md`: every branch that adds to
one shared file conflicts with the others.

## A branch that still adds to bot-testing.md

Its merge of develop conflicts there. Take develop's page and let the script move
the sections the branch added:

```bash
git merge origin/develop
```

```bash
git checkout --theirs docs/bot-testing.md
```

```bash
python3 scripts/split-bot-measurements.py --from ORIG_HEAD
```

It writes a file for each section the branch added or changed, and names any it
can't settle. Then `git add docs/bot-testing.md docs/bot-measurements` and commit
the merge.
