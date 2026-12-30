# #3615 strength51: roll-ups 184–189 against roll-up 183

This is a measurement only, with no code changes. Develop at `3c248f5fd` (roll-up 189, #10288)
is measured against the heuristic pinned at roll-up 183 (`615cb5c9d`, #10252).
The span is roll-ups 184 (#10254), 185 (#10264), 186 (#10271), 187 (#10274), 188 (#10279) and 189.
Together they change 332 files under `server/internal/aiseat`, not counting `pinned/` (+5,724 / −426).
Much of that is one mechanical change: battlefield loops in the heuristic now read `st.bfCards()`
instead of `st.bf`. Run on 2026-12-30 UTC, 12:34–14:15.

**Result: no strength regression.** Four-seat games are 292 / 284, +5 Elo (−24 to +33).
Heads-up is 191 / 193, −2 Elo (−37 to +33). The suite is +11 with 0 new misses. There were
**no stalls, crashes or draws** in 960 games. Nothing in 184–189 needed a bisect.

## Four-seat (multiplayer): six precon tables, 576 games

These are strength39–50's deals, 790880–790927, each one played in both seatings, with
`boteval strength --no-suite --parallel 1 --seeds 12` at `--seed` 790880, 790892, 790904 and
790916, `GOMAXPROCS=1` and `GOMEMLIMIT=3000MiB` each.

To keep every job under 25 minutes, each table ran on its own: one `--tables` lineup (that
precon table's four decks) for each of the four seeds, which makes 24 jobs of 24 games, four at a
time. Each job was wrapped in `timeout 25m`. The jobs took 7m31s–12m30s, and none hit the limit.
The deal seed is `--seed` plus the deal index, independent of the table's position, so these are
the same deals as a `--tables precon` run. There were 0 stalls and 0 draws. The mean winning
turn was 12.1.

| deals | RU189 / RU183 | share (Wilson 95%) | Elo (95%) | pairs (RU189 both / RU183 both / split) |
|---|---|---|---|---|
| 790880–790891 | 75 / 69 | 52.1% (44.0–60.1) | +14 (−42 to +71) | 4 / 1 / 67 |
| 790892–790903 | 71 / 73 | 49.3% (41.3–57.4) | −5 (−61 to +52) | 1 / 2 / 69 |
| 790904–790915 | 72 / 72 | 50.0% (41.9–58.1) | 0 (−56 to +56) | 0 / 0 / 72 |
| 790916–790927 | 74 / 70 | 51.4% (43.3–59.4) | +10 (−47 to +66) | 2 / 0 / 70 |
| **all** | **292 / 284** | **50.7% (46.6–54.8)** | **+5 (−24 to +33)** | 7 / 3 / 278 |

By table, 96 games each. No table is significant.

| table | RU189 / RU183 | share (Wilson 95%) | Elo (95%) | one-sided (RU189 / RU183) |
|---|---|---|---|---|
| BLC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) | 0 / 0 |
| LCC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) | 0 / 0 |
| MKC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) | 1 / 1 |
| OTC | 49 / 47 | 51.0% (41.2–60.8) | +7 (−62 to +76) | 3 / 2 |
| DSC | 50 / 46 | 52.1% (42.2–61.8) | +14 (−55 to +84) | 2 / 0 |
| M3C | 49 / 47 | 51.0% (41.2–60.8) | +7 (−62 to +76) | 1 / 0 |

The 10 deals that went to one build in both seatings:
- RU189 (7): MKC 790925; OTC 790889, 790890, 790920; DSC 790890, 790901; M3C 790881.
- RU183 (3): MKC 790903; OTC 790885, 790894.

That's 10, against strength50's 13. A 7 / 3 split is within noise (a fair coin gives 3 or fewer
of 10 about 17% of the time). OTC is this round's most one-sided table (5 of its 48 deals).
M3C, the most one-sided table in strength49 and strength50, has 1.

## Heads-up: 384 games

strength23–50's setup, with the same deals:
- `boteval arena --seats heuristic,heuristic-pinned`, then the same with the seats swapped.
- Six two-deck lineups: `blc-animated-army`/`blc-family-matters`, `lcc-blood-rites`/`lcc-explorers-of-the-deep`, `mkc-blame-game`/`mkc-deep-clue-sea`, `otc-most-wanted`/`otc-desert-bloom`, `dsc-endless-punishment`/`dsc-miracle-worker` and `m3c-tricky-terrain`/`m3c-graveyard-overdrive`.
- Deals 788000 + 100·lineup + 0–31, `--games 32 --lockstep --starting-life 40 --turn-budget 60 --block-grace 0`, `GOMAXPROCS=1`, four at a time (12:34–12:44).

Every game was decided, 0 stalls. The mean winning turn was 10.2.

| lineup | RU189 / RU183 | share (Wilson 95%) | Elo (95%) | pairs (RU189 both / RU183 both / split) |
|---|---|---|---|---|
| BLC, LCC, MKC, OTC, DSC (each) | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| M3C | 31 / 33 | 48.4% (36.6–60.4) | −11 (−95 to +73) | 0 / 1 / 31 |
| **all** | **191 / 193** | **49.7% (44.8–54.7)** | **−2 (−37 to +33)** | 0 / 1 / 191 |

Every heads-up deal but one split: whoever had the stronger deck seat won, in both seatings.
The one exception is M3C 788518, which RU183 won in both seatings (turn 10 holding
`m3c-graveyard-overdrive`, turn 9 holding `m3c-tricky-terrain`). One deal in 192 is not a
regression, so it isn't filed.

## The suite

`boteval strength --no-games` on `3c248f5fd` against the RU183 pin gives **2880 / 3066**,
against the pin's 2869. That's +11: targeting 121 against 120, choice 90 against 88, and judged
2451 against 2443. There are **0 new misses**, and the pin passes none of the 186 positions the
current heuristic misses. Combat 100, mana 76 and multiplayer 42 are equal. 186 misses are known
(strength50: 185). The suite grew from 3055 to 3066 positions in the span.

## Not run

The #7943 pile-on pressure set (pile4's lane).

## Games tally

The runs wrote 36 new files under [`games-tally/`](games-tally/): 24 four-seat strength runs
of 24 games (each of the six tables at each of the four seeds) and twelve heads-up arena runs
of 32. That is all 960 games.

## Tests

Full `go test ./...` ran on develop `3c248f5fd` in a clean worktree of that commit with no pin
(`GOTOOLCHAIN=go1.27.5 go test -p 2 -timeout 60m ./...`): 101 packages ok, exit 0 (13:44–14:15). This round adds no tests,
so `-count=20` doesn't apply.

## Method

- `scripts/pin-heuristic.sh 615cb5c9d` ran in a worktree of `3c248f5fd`. The pin compiled unchanged and wasn't committed.
- Decks came from the `work/s82-cards` dump, with its 35 `reversible_card` printings flattened to their front face. All six tables loaded (41,729 cards).
- The box has 4 cores and 15 GB. Heads-up ran first, four at a time, then four-seat, four jobs at once, then the suite (31 s), then the full `go test`.
- A first four-seat attempt, which put two tables in each job, was stopped after about 3 minutes to switch to one table per job. It had written no tally files, and none of its games are counted.

## Reading with strength39–50

- strength39 (145–147 against 144): −7, heads-up 0
- strength40 (149 against 148): 0, heads-up 0
- strength41 (150 against 149): −10, heads-up +2
- strength42 (151–152 against 150): +5, heads-up +2
- strength43 (153–154 against 152): +8, heads-up 0
- strength44 (155–156 against 154): 0, heads-up 0
- strength45 (159–162 against 158): +5, heads-up −2
- strength46 (163–166 against 162): −2, heads-up +5
- strength47 (167–170 against 166): +6, heads-up −2
- strength48 (171–174 against 170): +4, heads-up 0
- strength49 (175–179 against 174): +8, heads-up 0
- strength50 (180–183 against 179): −6, heads-up 0
- **strength51 (184–189 against 183): +5 (−24 to +33), heads-up −2 (−37 to +33)**

Roll-ups 190 and later are strength52's span.
