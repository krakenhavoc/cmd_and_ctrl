# How the heuristic decides

One file per entry, named `<issue>-<slug>.md`: what the bot got wrong, what it
does now, the `Config` switch and its file, and the `heuristic-…` seat that plays
without it. The games that measured it go in
[`../bot-measurements/`](../bot-measurements/README.md). The guide to a bot seat is
[`../bot.md`](../bot.md).

A new entry is a new file. It needs no line in `bot.md` or here. A change to what
an entry says goes in that entry; a new switch that only touches the same subject
gets its own file and a link, because two branches that add to one file conflict.

Entries written before #8235 were sections of `bot.md`. [moved.md](moved.md) lists
them in their old order. That list is closed.

## A branch that still adds to bot.md

Its merge of develop, or a cherry-pick or rebase of its commits onto develop, stops
on `docs/bot.md`. Leave the conflict as it is and run this at each stop:

```bash
python3 scripts/split-bot-md.py --carry
```

It writes a file for each entry the branch added, merges the ones it changed into
their files, and names any it can't settle. Then `git add docs` and the other files
it lists, and commit or `--continue`.

If git merges `docs/bot.md` without stopping and an entry is left in it,
`TestBotMDHoldsNoEntries` fails and names the heading. Move it to a file here.
