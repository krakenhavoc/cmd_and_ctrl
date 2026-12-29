# #3615 strength43: roll-ups 153–154 against roll-up 152

Measurement only: no code changes. Develop at `38a9116db` (roll-up 154, #10053)
is measured against the heuristic pinned at roll-up 152 (`0f3e78b848`, #10029),
so the span is roll-ups 153 (#10032) and 154. Together they change 55 files
under `server/internal/aiseat` (+2,184 / −44). Run on 2026-12-29 UTC,
05:35–07:50, after strength42 posted its result (roll-up 152 against 150: +5
four-seat, +2 heads-up).

**Result: no regression.** Four-seat games are 295 / 281, +8 Elo (−20 to +37).
Heads-up is 192 / 192, 0 Elo (−35 to +35). The suite is +1 with 0 new misses.
There were no stalls, no draws and no crashes in 960 games, so there was
nothing to bisect.

## Four-seat (multiplayer): six precon tables, 576 games

These are strength39–42's deals, 790880–790927, each one played in both
seatings, with `boteval strength --tables precon --no-suite --parallel 1
--seeds 12` at `--seed` 790880, 790892, 790904 and 790916, four processes at
once. Every process had `GOMAXPROCS=1` and `GOMEMLIMIT=3000MiB`, and all four
ran to the end. There were 0 stalls and 0 draws. The mean winning turn was 12.2
for both builds.

| deals | RU154 / RU152 | share (Wilson 95%) | Elo (95%) | pairs (RU154 both / RU152 both / split) |
|---|---|---|---|---|
| 790880–790891 | 74 / 70 | 51.4% (43.3–59.4) | +10 (−47 to +66) | 6 / 4 / 62 |
| 790892–790903 | 75 / 69 | 52.1% (44.0–60.1) | +14 (−42 to +71) | 3 / 0 / 69 |
| 790904–790915 | 72 / 72 | 50.0% (41.9–58.1) | 0 (−56 to +56) | 1 / 1 / 70 |
| 790916–790927 | 74 / 70 | 51.4% (43.3–59.4) | +10 (−47 to +66) | 3 / 1 / 68 |
| **all** | **295 / 281** | **51.2% (47.1–55.3)** | **+8 (−20 to +37)** | 13 / 6 / 269 |

By table, 96 games each. No table is significant.

| table | RU154 / RU152 | share (Wilson 95%) | Elo (95%) | one-sided (RU154 / RU152) |
|---|---|---|---|---|
| BLC | 50 / 46 | 52.1% (42.2–61.8) | +14 (−55 to +84) | 3 / 1 |
| LCC | 51 / 45 | 53.1% (43.2–62.8) | +22 (−47 to +91) | 4 / 1 |
| MKC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) | 1 / 1 |
| OTC | 51 / 45 | 53.1% (43.2–62.8) | +22 (−47 to +91) | 4 / 1 |
| DSC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) | 1 / 1 |
| M3C | 47 / 49 | 49.0% (39.2–58.8) | −7 (−76 to +62) | 0 / 1 |

The 19 deals that went to one build in both seatings:
- RU154 (13): BLC 790883, 790888, 790908; LCC 790880, 790883, 790899, 790903; MKC 790893; OTC 790887, 790891, 790920, 790926; DSC 790919.
- RU152 (6): BLC 790881; LCC 790904; MKC 790882; OTC 790918; DSC 790887; M3C 790888.

The lean is to the newer build, 13 to 6 (p = 0.17, two-sided sign test).
**OTC**, strength42's watch, leans the same way again (4 to 1, as it did for
RU152 against RU150), so it's improving, not regressing. **BLC** is 3 to 1.

## Heads-up: 384 games

This is strength23–42's setup with the same deals:
- `boteval arena --seats heuristic,heuristic-pinned`, then the same with the seats swapped.
- Six two-deck lineups: `blc-animated-army`/`blc-family-matters`, `lcc-blood-rites`/`lcc-explorers-of-the-deep`, `mkc-blame-game`/`mkc-deep-clue-sea`, `otc-most-wanted`/`otc-desert-bloom`, `dsc-endless-punishment`/`dsc-miracle-worker` and `m3c-tricky-terrain`/`m3c-graveyard-overdrive`.
- Deals 788000 + 100·lineup + 0–31, `--games 32 --lockstep --starting-life 40 --turn-budget 60 --block-grace 0`, `GOMAXPROCS=1`, four at a time, run before the four-seat games.

Every game was decided. The mean winning turn was 10.1.

| lineup | RU154 / RU152 | share (Wilson 95%) | Elo (95%) | pairs (RU154 both / RU152 both / split) |
|---|---|---|---|---|
| BLC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| LCC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| MKC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| OTC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| DSC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| M3C | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| **all** | **192 / 192** | **50.0% (45.0–55.0)** | **0 (−35 to +35)** | 0 / 0 / 192 |

Every heads-up deal split by seat order: the two builds play these 2-player
games the same way.

## The suite

`boteval strength --no-games` on `38a9116db` against the RU152 pin: **2816 / 3004**,
against the pin's 2815 (+1, in choice: 88 against 87), with **0 new misses**.
Combat 100, targeting 118, mana 76 and multiplayer 42 are equal; judged is 2392
for both. 188 misses are known.

## Not run

The #7943 pile-on pressure set.

## Games tally

The runs wrote 16 new files under [`games-tally/`](games-tally/): four four-seat
strength runs of 144 games and twelve heads-up arena runs of 32. That is 960 games.

## Tests

Full `go test ./...` passed on develop `38a9116db`, in a clean checkout with no
pin (`GOTOOLCHAIN=go1.27.5 go test -p 2 -timeout 50m ./...`, 101 packages ok, exit 0). This round adds no
tests, so `-count=20` doesn't apply.

## Method

- `scripts/pin-heuristic.sh 0f3e78b848` ran in a checkout of `38a9116db`. It compiled unchanged and wasn't committed.
- Decks came from the `work/s82-cards` dump, with its 35 `reversible_card` printings flattened to their front face. All six tables loaded (41,729 cards).
- The box has 4 cores and 15 GB. Heads-up ran first, four at a time, then four-seat, four processes at once. The suite and `go test` ran after that.

## Reading with strength30–42

- strength39 (145–147 against 144): −7, heads-up 0
- strength40 (149 against 148): 0, heads-up 0
- strength41 (150 against 149): −10, heads-up +2
- strength42 (151–152 against 150): +5, heads-up +2
- **strength43 (153–154 against 152): +8 (−20 to +37), heads-up 0 (−35 to +35)**
