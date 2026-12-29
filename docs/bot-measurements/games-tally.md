# How many games the bots have played

The owner asked how many games the bots have played, and nobody kept a total
(#8662). This page has the total. The tally behind it is
[`games-tally/`](games-tally/), with one small CSV file for each run that
played games.

<!-- games-tally:begin (boteval tally --md rewrites this block) -->

**87,422 games** as of 2026-12-29: 29,733 measured in 1584 runs, and an estimated 57,689 from the write-ups made before the tally existed.

| tool | games |
|---|---:|
| backfill | 57,689 |
| strength | 17,112 |
| arena | 8,373 |
| arena-pressure | 4,248 |

<!-- games-tally:end -->

The total above is a snapshot. Branches add tally files without touching this
page, so it lags behind them. Run `boteval tally` from `server/` for the
current sum.

## What adds to it

- **`boteval arena`** adds one line when it finishes, with or without
  `--pressure`. The line counts the games it actually played, so a run stopped
  with Ctrl-C counts what it played before it stopped. Its tool is `arena`, or
  `arena-pressure` for a `--pressure` run.
- **`boteval strength`** adds one line for each table size it played.
  `--no-games` plays none and adds none.
- **`boteval pressure` adds nothing**: it re-reads the `games.jsonl` of an
  arena run that is already counted. `boteval suite` asks positions and plays
  no games. `scripts/pin-heuristic.sh` freezes code and plays no games.
- **`scripts/curated-arena.sh`** runs `boteval arena`, so it adds a line too.
  The nightly CI job's lines are written on a runner and thrown away with it:
  only runs made in a checkout that someone commits are kept.

`--no-tally`, or `CMDCTRL_GAMES_TALLY=off` in the environment, skips the line
for a smoke run or a rerun you don't want counted twice. `--tally-dir DIR`
writes the line somewhere else. `scripts/go-docker.sh` passes
`CMDCTRL_GAMES_TALLY` through to the container.

## The files

Each run writes a new file, `games-tally/<UTC time>-<tool>-<random>.csv`, and
never opens an existing one. Two branches that both played games therefore add
two different files, and git merges them without a conflict. Commit the file
with the branch's measurement. Each file has this header and one or more lines:

```
date,tool,rev,table,seats,games,estimate,note
2026-12-27T08:14:02Z,arena,feat/bot-r11-x-1@0123456789ab,commander,4,24,0,heuristic heuristic heuristic heuristic
```

| column | what it holds |
|---|---|
| `date` | when the run finished, in UTC (a bare `YYYY-MM-DD` also parses) |
| `tool` | `arena`, `arena-pressure`, `strength`, or `backfill` |
| `rev` | `branch@sha` of the checkout the run was started in |
| `table` | the arena's table kind (`commander`, `two-headed-giant`, `emperor`, `archenemy`, `planechase`, or a format such as `oathbreaker`), or strength's `--tables` value |
| `seats` | seats at each table, or 0 for the backfill |
| `games` | games played to a win, a draw, a stall or the turn budget |
| `estimate` | `1` for a count that wasn't measured as the games were played |
| `note` | the contestants, or how an estimate was made |

`TestTheRepositoryTallyParses` (`server/internal/gamestally`) reads every file
on each CI run, so a malformed line fails there rather than in the next sum.

## The backfill estimate

The games played before this tally existed are one line, marked as an
estimate. `boteval tally --backfill` reads every write-up in this directory
(not `README.md`, `moved.md` or this page) and takes the largest game count
each one names. It counts phrases like "240 all-heuristic four-seat games" and
"a 48-game run", and results like "29 / 48, 60.4%" and "won 144 of 288,
50.0%". It skips seed names ("the 1000 game"), suite and judged counts, and
decision shares ("112/5391 (2.1%)").

On 2026-12-27 that read 57,689 games from 686 write-ups. The other 91 name no
game count. Read it as a rough lower bound:

- A write-up that reports several runs counts only its largest.
- Write-ups that name no count add nothing.
- Measurements still on the old `bot-testing.md` page, and pages in
  [`../bot/`](../bot/), aren't read.
- A write-up that repeats another's games counts them again.

`boteval tally --backfill` prints each file's count and the phrase it read it
from. `--write` records the sum, and it's refused while a backfill line exists.

## Commands

From `server/`:

```bash
go run ./cmd/boteval tally            # the total, measured and estimated, by tool
go run ./cmd/boteval tally --md       # also rewrite the block at the top of this page
go run ./cmd/boteval tally --json
go run ./cmd/boteval tally --backfill # each write-up's largest count, and their sum
```
