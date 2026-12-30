# #3615 strength50: roll-ups 180–183 against roll-up 179

This is a measurement only, with no code changes. Develop at `615cb5c9d` (roll-up 183, #10252)
is measured against the heuristic pinned at roll-up 179 (`426d4d1e4`, #10227).
The span is roll-ups 180 (#10233), 181 (#10239), 182 (#10249) and 183. Together they change
68 files under `server/internal/aiseat`, not counting `pinned/` (+2,981 / −100). Run on
2026-12-30 UTC, 08:33–10:52. Develop reached roll-up 186 during the run; roll-ups 184–186 are left for the next round.

**Result: no strength regression.** Four-seat games are 283 / 293, −6 Elo (−34 to +22).
Heads-up is 192 / 192, 0 Elo (−35 to +35). The suite is +9 with 0 new misses. There were
**no stalls, crashes or draws** in 960 games. Nothing in 180–183 needed a bisect.

## Four-seat (multiplayer): six precon tables, 576 games

These are strength39–49's deals, 790880–790927, each one played in both seatings, with
`boteval strength --no-suite --parallel 1 --seeds 12` at `--seed` 790880, 790892, 790904 and
790916, four processes at once, `GOMAXPROCS=1` and `GOMEMLIMIT=3000MiB` each.

The first run used `--tables precon` and was stopped at a 30-minute limit of the session's job
runner after 64–70 games per process (no crash; the tool printed `context canceled`). Tables BLC and LCC
(games 1–48 of each process) had finished by then. Their 192 results are taken from that run's
per-game log lines, so they have **no games-tally file**. Tables MKC, OTC, DSC and M3C were
then run again in full as an explicit four-table `--tables` list (44m35s–45m40s per process).
The deal seed is `--seed` plus the deal index, independent of the table's position, so these are
the same deals as a `--tables precon` run. There were 0 stalls and 0 draws. The mean winning
turn was 12.2.

| deals | RU183 / RU179 | share (Wilson 95%) | Elo (95%) | pairs (RU183 both / RU179 both / split) |
|---|---|---|---|---|
| 790880–790891 | 70 / 74 | 48.6% (40.6–56.7) | −10 (−66 to +47) | 0 / 2 / 70 |
| 790892–790903 | 71 / 73 | 49.3% (41.3–57.4) | −5 (−61 to +52) | 1 / 2 / 69 |
| 790904–790915 | 71 / 73 | 49.3% (41.3–57.4) | −5 (−61 to +52) | 2 / 3 / 67 |
| 790916–790927 | 71 / 73 | 49.3% (41.3–57.4) | −5 (−61 to +52) | 1 / 2 / 69 |
| **all** | **283 / 293** | **49.1% (45.1–53.2)** | **−6 (−34 to +22)** | 4 / 9 / 275 |

By table, 96 games each. No table is significant.

| table | RU183 / RU179 | share (Wilson 95%) | Elo (95%) | one-sided (RU183 / RU179) |
|---|---|---|---|---|
| BLC | 47 / 49 | 49.0% (39.2–58.8) | −7 (−76 to +62) | 0 / 1 |
| LCC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) | 0 / 0 |
| MKC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) | 0 / 0 |
| OTC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) | 2 / 2 |
| DSC | 46 / 50 | 47.9% (38.2–57.8) | −14 (−84 to +55) | 0 / 2 |
| M3C | 46 / 50 | 47.9% (38.2–57.8) | −14 (−84 to +55) | 2 / 4 |

The 13 deals that went to one build in both seatings:
- RU183 (4): OTC 790913, 790914; M3C 790899, 790924.
- RU179 (9): BLC 790897; OTC 790912, 790920; DSC 790890, 790904; M3C 790889, 790895, 790913, 790923.

That's 13 against strength49's 25. A 4 / 9 split of one-sided deals is within noise
(a fair coin gives 4 or fewer of 13 about 13% of the time). M3C is again the most one-sided
table (6 of its 48 deals).

## Heads-up: 384 games

strength23–49's setup, with the same deals:
- `boteval arena --seats heuristic,heuristic-pinned`, then the same with the seats swapped.
- Six two-deck lineups: `blc-animated-army`/`blc-family-matters`, `lcc-blood-rites`/`lcc-explorers-of-the-deep`, `mkc-blame-game`/`mkc-deep-clue-sea`, `otc-most-wanted`/`otc-desert-bloom`, `dsc-endless-punishment`/`dsc-miracle-worker` and `m3c-tricky-terrain`/`m3c-graveyard-overdrive`.
- Deals 788000 + 100·lineup + 0–31, `--games 32 --lockstep --starting-life 40 --turn-budget 60 --block-grace 0`, `GOMAXPROCS=1`, four at a time (08:33–08:43).

Every game was decided, 0 stalls. The mean winning turn was 10.2.

| lineup | RU183 / RU179 | share (Wilson 95%) | Elo (95%) | pairs (RU183 both / RU179 both / split) |
|---|---|---|---|---|
| BLC, LCC, MKC, OTC, DSC, M3C (each) | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| **all** | **192 / 192** | **50.0% (45.0–55.0)** | **0 (−35 to +35)** | 0 / 0 / 192 |

Every heads-up deal split: whoever had the stronger deck seat won, in both seatings.

## The suite

`boteval strength --no-games` on `615cb5c9d` against the RU179 pin gives **2870 / 3055**,
against the pin's 2861. That's +9: choice 89 against 88, and judged 2443 against 2435.
There are **0 new misses**. Combat 100, targeting 120, mana 76 and multiplayer 42 are equal.
185 misses are known (strength49: 187). The suite grew from 3048 to 3055 positions in the span.

## Not run

The #7943 pile-on pressure set (pile4's lane).

## Games tally

The runs wrote 16 new files under [`games-tally/`](games-tally/): four four-seat strength runs
of 96 games (MKC, OTC, DSC, M3C) and twelve heads-up arena runs of 32. That is 768 games. The
192 BLC and LCC four-seat games from the stopped first run are counted above but have no tally file.

## Tests

Full `go test ./...` ran on develop `615cb5c9d` in a clean worktree of that commit with no pin
(`GOTOOLCHAIN=go1.27.5 go test -p 2 -timeout 60m ./...`): 101 packages ok, exit 0 (10:29–10:52). This round adds no tests,
so `-count=20` doesn't apply.

## Method

- `scripts/pin-heuristic.sh 426d4d1e4` ran in a worktree of `615cb5c9d`. The pin compiled unchanged and wasn't committed.
- Decks came from the `work/s82-cards` dump, with its 35 `reversible_card` printings flattened to their front face. All six tables loaded (41,729 cards).
- The box has 4 cores and 15 GB. Heads-up ran first, four at a time, then four-seat, four processes at once, then the suite, then the full `go test`.

## Reading with strength39–49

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
- **strength50 (180–183 against 179): −6 (−34 to +22), heads-up 0 (−35 to +35)**

Roll-ups 184 and later are strength51's span.
