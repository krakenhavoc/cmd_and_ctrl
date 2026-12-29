# #3615 strength46: roll-ups 163–166 against roll-up 162

Measurement only: no code changes. Develop at `02bf55c8a` (roll-up 166, #10141)
is measured against the heuristic pinned at roll-up 162 (`86fd214c90`, #10106),
so the span is roll-ups 163 (#10108), 164 (#10129), 165 (#10133) and 166.
Together they change 107 files under `server/internal/aiseat` (+4,519 / −122).
Run on 2026-12-29 UTC, 16:26–19:00, after strength45 posted its result
(roll-up 162 against 158: +5 four-seat, −2 heads-up). Roll-up 167 (#10144) had
not merged when the run started, so it is not in the span.

**Result: no regression.** Four-seat games are 286 / 290, −2 Elo (−31 to +26).
Heads-up is 195 / 189, +5 Elo (−29 to +40). The suite is +6 with 0 new misses.
There were no stalls, no draws and no crashes in 960 games, so there was
nothing to bisect.

## Four-seat (multiplayer): six precon tables, 576 games

These are strength39–45's deals, 790880–790927, each one played in both
seatings, with `boteval strength --tables precon --no-suite --parallel 1
--seeds 12` at `--seed` 790880, 790892, 790904 and 790916, four processes at
once. Every process had `GOMAXPROCS=1` and `GOMEMLIMIT=3000MiB`, and all four
ran to the end. There were 0 stalls and 0 draws. The mean winning turn was 12.3.

| deals | RU166 / RU162 | share (Wilson 95%) | Elo (95%) | pairs (RU166 both / RU162 both / split) |
|---|---|---|---|---|
| 790880–790891 | 72 / 72 | 50.0% (41.9–58.1) | 0 (−56 to +56) | 0 / 0 / 72 |
| 790892–790903 | 72 / 72 | 50.0% (41.9–58.1) | 0 (−56 to +56) | 2 / 2 / 68 |
| 790904–790915 | 73 / 71 | 50.7% (42.6–58.7) | +5 (−52 to +61) | 1 / 0 / 71 |
| 790916–790927 | 69 / 75 | 47.9% (39.9–56.0) | −14 (−71 to +42) | 0 / 3 / 69 |
| **all** | **286 / 290** | **49.7% (45.6–53.7)** | **−2 (−31 to +26)** | 3 / 5 / 280 |

By table, 96 games each. No table is significant.

| table | RU166 / RU162 | share (Wilson 95%) | Elo (95%) | one-sided (RU166 / RU162) |
|---|---|---|---|---|
| BLC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) | 1 / 1 |
| LCC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) | 0 / 0 |
| MKC | 47 / 49 | 49.0% (39.2–58.8) | −7 (−76 to +62) | 0 / 1 |
| OTC | 46 / 50 | 47.9% (38.2–57.8) | −14 (−84 to +55) | 0 / 2 |
| DSC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) | 0 / 0 |
| M3C | 49 / 47 | 51.0% (41.2–60.8) | +7 (−62 to +76) | 2 / 1 |

The 8 deals that went to one build in both seatings:
- RU166 (3): BLC 790896; M3C 790899, 790910.
- RU162 (5): BLC 790918; MKC 790894; OTC 790903, 790920; M3C 790916.

They split 3 to 5, against strength45's 16 one-sided deals over a span of the
same length. OTC is the lowest table at 46 / 50, well inside noise; OTC 790903
also went one way in strength45 (to RU158), so it is a deal that flips with
small changes rather than a lean.

## Heads-up: 384 games

This is strength23–45's setup with the same deals:
- `boteval arena --seats heuristic,heuristic-pinned`, then the same with the seats swapped.
- Six two-deck lineups: `blc-animated-army`/`blc-family-matters`, `lcc-blood-rites`/`lcc-explorers-of-the-deep`, `mkc-blame-game`/`mkc-deep-clue-sea`, `otc-most-wanted`/`otc-desert-bloom`, `dsc-endless-punishment`/`dsc-miracle-worker` and `m3c-tricky-terrain`/`m3c-graveyard-overdrive`.
- Deals 788000 + 100·lineup + 0–31, `--games 32 --lockstep --starting-life 40 --turn-budget 60 --block-grace 0`, `GOMAXPROCS=1`, four at a time, run before the four-seat games.

Every game was decided. The mean winning turn was 10.1.

| lineup | RU166 / RU162 | share (Wilson 95%) | Elo (95%) | pairs (RU166 both / RU162 both / split) |
|---|---|---|---|---|
| BLC | 33 / 31 | 51.6% (39.6–63.4) | +11 (−73 to +95) | 1 / 0 / 31 |
| LCC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| MKC | 34 / 30 | 53.1% (41.1–64.8) | +22 (−63 to +106) | 2 / 0 / 30 |
| OTC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| DSC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| M3C | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| **all** | **195 / 189** | **50.8% (45.8–55.7)** | **+5 (−29 to +40)** | 3 / 0 / 189 |

Three heads-up deals went to RU166 in both seatings and none to RU162:
- BLC 788009 (turns 13 and 10).
- MKC 788218 (turns 15 and 12). This is the deal strength45 listed as going to RU158 in both seatings. It now goes to the newer build both ways, so last round's one-sided result didn't repeat.
- MKC 788224 (turns 12 and 9).

## The suite

`boteval strength --no-games` on `02bf55c8a` against the RU162 pin: **2830 / 3017**,
against the pin's 2824 (+6: choice 88 against 87, judged 2406 against 2401),
with **0 new misses**. Combat 100, targeting 118, mana 76 and multiplayer 42 are
equal. 187 misses are known (strength45: 187). The suite grew from 3012 to
3017 positions in the span.

## Not run

The #7943 pile-on pressure set (pile4's lane).

## Games tally

The runs wrote 16 new files under [`games-tally/`](games-tally/): four four-seat
strength runs of 144 games and twelve heads-up arena runs of 32. That is 960 games.

## Tests

Full `go test ./...` passed on develop `02bf55c8a`, in a clean worktree of
that commit with no pin (`GOTOOLCHAIN=go1.27.5 go test -p 2 -timeout 60m ./...`),
run after the games: 101 packages ok, 0 test failures. This round adds no
tests, so `-count=20` doesn't apply.

## Method

- `scripts/pin-heuristic.sh 86fd214c9` ran in a worktree of `02bf55c8a`. It compiled unchanged and wasn't committed.
- Decks came from the `work/s82-cards` dump, with its 35 `reversible_card` printings flattened to their front face. All six tables loaded (41,729 cards).
- The box has 4 cores and 15 GB. Heads-up ran first, four at a time, then four-seat, four processes at once. The suite started once the first four-seat process finished, and `go test` after all games.

## Reading with strength39–45

- strength39 (145–147 against 144): −7, heads-up 0
- strength40 (149 against 148): 0, heads-up 0
- strength41 (150 against 149): −10, heads-up +2
- strength42 (151–152 against 150): +5, heads-up +2
- strength43 (153–154 against 152): +8, heads-up 0
- strength44 (155–156 against 154): 0, heads-up 0
- strength45 (159–162 against 158): +5, heads-up −2
- **strength46 (163–166 against 162): −2 (−31 to +26), heads-up +5 (−29 to +40)**

Roll-ups 157–158 fall between strength44's measured build and strength45's pin
and were not measured on their own. Roll-up 167 and later are strength47's span.
