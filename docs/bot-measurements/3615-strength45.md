# #3615 strength45: roll-ups 159–162 against roll-up 158

Measurement only: no code changes. Develop at `86fd214c90` (roll-up 162, #10106)
is measured against the heuristic pinned at roll-up 158 (`697af8a125`, #10090),
so the span is roll-ups 159 (#10100), 160 (#10103), 161 (#10104) and 162.
Together they change 100 files under `server/internal/aiseat` (+3,965 / −58).
Run on 2026-12-29 UTC, 13:08–15:35, after strength44 posted its result
(roll-up 156 against 154: 0 four-seat, 0 heads-up). Roll-ups 157–158 were
measured by nobody on their own; they sit inside the pin, so this span starts
at 159.

**Result: no regression.** Four-seat games are 292 / 284, +5 Elo (−24 to +33).
Heads-up is 191 / 193, −2 Elo (−37 to +33). The suite is +6 with 0 new misses.
There were no stalls, no draws and no crashes in 960 games, so there was
nothing to bisect.

## Four-seat (multiplayer): six precon tables, 576 games

These are strength39–44's deals, 790880–790927, each one played in both
seatings, with `boteval strength --tables precon --no-suite --parallel 1
--seeds 12` at `--seed` 790880, 790892, 790904 and 790916, four processes at
once. Every process had `GOMAXPROCS=1` and `GOMEMLIMIT=3000MiB`, and all four
ran to the end. There were 0 stalls and 0 draws. The mean winning turn was 12.2
for both builds.

| deals | RU162 / RU158 | share (Wilson 95%) | Elo (95%) | pairs (RU162 both / RU158 both / split) |
|---|---|---|---|---|
| 790880–790891 | 72 / 72 | 50.0% (41.9–58.1) | 0 (−56 to +56) | 1 / 1 / 70 |
| 790892–790903 | 73 / 71 | 50.7% (42.6–58.7) | +5 (−52 to +61) | 3 / 2 / 67 |
| 790904–790915 | 76 / 68 | 52.8% (44.7–60.8) | +19 (−37 to +76) | 4 / 0 / 68 |
| 790916–790927 | 71 / 73 | 49.3% (41.3–57.4) | −5 (−61 to +52) | 2 / 3 / 67 |
| **all** | **292 / 284** | **50.7% (46.6–54.8)** | **+5 (−24 to +33)** | 10 / 6 / 272 |

By table, 96 games each. No table is significant.

| table | RU162 / RU158 | share (Wilson 95%) | Elo (95%) | one-sided (RU162 / RU158) |
|---|---|---|---|---|
| BLC | 49 / 47 | 51.0% (41.2–60.8) | +7 (−62 to +76) | 2 / 1 |
| LCC | 49 / 47 | 51.0% (41.2–60.8) | +7 (−62 to +76) | 1 / 0 |
| MKC | 49 / 47 | 51.0% (41.2–60.8) | +7 (−62 to +76) | 3 / 2 |
| OTC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) | 2 / 2 |
| DSC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) | 1 / 1 |
| M3C | 49 / 47 | 51.0% (41.2–60.8) | +7 (−62 to +76) | 1 / 0 |

The 16 deals that went to one build in both seatings:
- RU162 (10): BLC 790886, 790918; LCC 790908; MKC 790892, 790914, 790919; OTC 790911, 790914; DSC 790896; M3C 790899.
- RU158 (6): BLC 790919; MKC 790882, 790921; OTC 790902, 790903; DSC 790919.

They split 10 to 6. A four-roll-up span moves twice as many four-seat deals
as strength44's two (16 one-sided against 8), but no table leans: every table
is within one game of even.

## Heads-up: 384 games

This is strength23–44's setup with the same deals:
- `boteval arena --seats heuristic,heuristic-pinned`, then the same with the seats swapped.
- Six two-deck lineups: `blc-animated-army`/`blc-family-matters`, `lcc-blood-rites`/`lcc-explorers-of-the-deep`, `mkc-blame-game`/`mkc-deep-clue-sea`, `otc-most-wanted`/`otc-desert-bloom`, `dsc-endless-punishment`/`dsc-miracle-worker` and `m3c-tricky-terrain`/`m3c-graveyard-overdrive`.
- Deals 788000 + 100·lineup + 0–31, `--games 32 --lockstep --starting-life 40 --turn-budget 60 --block-grace 0`, `GOMAXPROCS=1`, four at a time, run before the four-seat games.

Every game was decided. The mean winning turn was 10.0.

| lineup | RU162 / RU158 | share (Wilson 95%) | Elo (95%) | pairs (RU162 both / RU158 both / split) |
|---|---|---|---|---|
| BLC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| LCC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| MKC | 31 / 33 | 48.4% (36.6–60.4) | −11 (−95 to +73) | 0 / 1 / 31 |
| OTC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| DSC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| M3C | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| **all** | **191 / 193** | **49.7% (44.8–54.7)** | **−2 (−37 to +33)** | 0 / 1 / 191 |

One heads-up deal went to one build in both seatings: MKC 788218, won by
RU158 at turn 12 (RU162 on `mkc-blame-game`) and turn 13 (RU162 on
`mkc-deep-clue-sea`). strength43 and strength44 had none. One deal in 192 is inside noise; it is listed so a later round can
see whether it repeats.

## The suite

`boteval strength --no-games` on `86fd214c90` against the RU158 pin: **2825 / 3012**,
against the pin's 2819 (+6: choice 88 against 87, judged 2401 against 2396),
with **0 new misses**. Combat 100, targeting 118, mana 76 and multiplayer 42 are
equal. 187 misses are known (strength44: 187). The suite grew from 3004 to
3012 positions in the span.

## Not run

The #7943 pile-on pressure set (pile4's lane).

## Games tally

The runs wrote 16 new files under [`games-tally/`](games-tally/): four four-seat
strength runs of 144 games and twelve heads-up arena runs of 32. That is 960 games.

## Tests

Full `go test ./...` passed on develop `86fd214c90`, in a clean checkout with no
pin (`GOTOOLCHAIN=go1.27.5 go test -p 1 -timeout 60m ./...`), run after the
games as strength44 advised: 101 packages ok, 0 test failures. The checkout
was this branch, whose Go code is develop unchanged. This round adds no tests, so `-count=20` doesn't
apply.

## Method

- `scripts/pin-heuristic.sh 697af8a125` ran in a worktree of `86fd214c90`. It compiled unchanged and wasn't committed.
- Decks came from the `work/s82-cards` dump, with its 35 `reversible_card` printings flattened to their front face. All six tables loaded (41,729 cards).
- The box has 4 cores and 15 GB. Heads-up ran first, four at a time, then four-seat, four processes at once. The suite and `go test` ran after that.

## Reading with strength30–44

- strength39 (145–147 against 144): −7, heads-up 0
- strength40 (149 against 148): 0, heads-up 0
- strength41 (150 against 149): −10, heads-up +2
- strength42 (151–152 against 150): +5, heads-up +2
- strength43 (153–154 against 152): +8, heads-up 0
- strength44 (155–156 against 154): 0, heads-up 0
- **strength45 (159–162 against 158): +5 (−24 to +33), heads-up −2 (−37 to +33)**

Roll-ups 157–158 fall between strength44's measured build and this pin and
were not measured on their own.
