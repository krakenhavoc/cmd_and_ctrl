# #3615 strength44: roll-ups 155–156 against roll-up 154

Measurement only: no code changes. Develop at `b5ca92bf48` (roll-up 156, #10074)
is measured against the heuristic pinned at roll-up 154 (`38a9116dbd`, #10053),
so the span is roll-ups 155 (#10058) and 156. Together they change 56 files
under `server/internal/aiseat` (+1,754 / −27). Run on 2026-12-29 UTC,
07:35–10:00, after strength43 posted its result (roll-up 154 against 152: +8
four-seat, 0 heads-up).

**Result: no regression.** Four-seat games are 288 / 288, 0 Elo (−28 to +28).
Heads-up is 192 / 192, 0 Elo (−35 to +35). The suite is +2 with 0 new misses.
There were no stalls, no draws and no crashes in 960 games, so there was
nothing to bisect.

## Four-seat (multiplayer): six precon tables, 576 games

These are strength39–43's deals, 790880–790927, each one played in both
seatings, with `boteval strength --tables precon --no-suite --parallel 1
--seeds 12` at `--seed` 790880, 790892, 790904 and 790916, four processes at
once. Every process had `GOMAXPROCS=1` and `GOMEMLIMIT=3000MiB`, and all four
ran to the end. There were 0 stalls and 0 draws. The mean winning turn was 12.2
for both builds.

| deals | RU156 / RU154 | share (Wilson 95%) | Elo (95%) | pairs (RU156 both / RU154 both / split) |
|---|---|---|---|---|
| 790880–790891 | 70 / 74 | 48.6% (40.6–56.7) | −10 (−66 to +47) | 0 / 2 / 70 |
| 790892–790903 | 73 / 71 | 50.7% (42.6–58.7) | +5 (−52 to +61) | 1 / 0 / 71 |
| 790904–790915 | 71 / 73 | 49.3% (41.3–57.4) | −5 (−61 to +52) | 1 / 2 / 69 |
| 790916–790927 | 74 / 70 | 51.4% (43.3–59.4) | +10 (−47 to +66) | 2 / 0 / 70 |
| **all** | **288 / 288** | **50.0% (45.9–54.1)** | **0 (−28 to +28)** | 4 / 4 / 280 |

By table, 96 games each. No table is significant.

| table | RU156 / RU154 | share (Wilson 95%) | Elo (95%) | one-sided (RU156 / RU154) |
|---|---|---|---|---|
| BLC | 47 / 49 | 49.0% (39.2–58.8) | −7 (−76 to +62) | 0 / 1 |
| LCC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) | 0 / 0 |
| MKC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) | 0 / 0 |
| OTC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) | 0 / 0 |
| DSC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) | 1 / 1 |
| M3C | 49 / 47 | 51.0% (41.2–60.8) | +7 (−62 to +76) | 3 / 2 |

The 8 deals that went to one build in both seatings:
- RU156 (4): DSC 790903; M3C 790907, 790920, 790924.
- RU154 (4): BLC 790910; DSC 790914; M3C 790882, 790891.

They split 4 to 4. Roll-ups 155–156 change fewer four-seat games than 153–154
did (8 one-sided deals against 19). M3C, strength43's lowest table, carries 5 of
the 8 and is even. OTC and LCC, which leaned to RU154 in strength43, have no
one-sided deal.

## Heads-up: 384 games

This is strength23–43's setup with the same deals:
- `boteval arena --seats heuristic,heuristic-pinned`, then the same with the seats swapped.
- Six two-deck lineups: `blc-animated-army`/`blc-family-matters`, `lcc-blood-rites`/`lcc-explorers-of-the-deep`, `mkc-blame-game`/`mkc-deep-clue-sea`, `otc-most-wanted`/`otc-desert-bloom`, `dsc-endless-punishment`/`dsc-miracle-worker` and `m3c-tricky-terrain`/`m3c-graveyard-overdrive`.
- Deals 788000 + 100·lineup + 0–31, `--games 32 --lockstep --starting-life 40 --turn-budget 60 --block-grace 0`, `GOMAXPROCS=1`, four at a time, run before the four-seat games.

Every game was decided. The mean winning turn was 10.0.

| lineup | RU156 / RU154 | share (Wilson 95%) | Elo (95%) | pairs (RU156 both / RU154 both / split) |
|---|---|---|---|---|
| BLC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| LCC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| MKC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| OTC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| DSC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| M3C | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| **all** | **192 / 192** | **50.0% (45.0–55.0)** | **0 (−35 to +35)** | 0 / 0 / 192 |

Every heads-up deal split by seat order, as in strength43.

## The suite

`boteval strength --no-games` on `b5ca92bf48` against the RU154 pin: **2817 / 3004**,
against the pin's 2815 (+2: choice 88 against 87, judged 2393 against 2392),
with **0 new misses**. Combat 100, targeting 118, mana 76 and multiplayer 42 are
equal. 187 misses are known (strength43: 188).

## Not run

The #7943 pile-on pressure set.

## Games tally

The runs wrote 16 new files under [`games-tally/`](games-tally/): four four-seat
strength runs of 144 games and twelve heads-up arena runs of 32. That is 960 games.

## Tests

Full `go test ./...` passed on develop `b5ca92bf48`, in a clean checkout with no
pin (`GOTOOLCHAIN=go1.27.5 go test -p 1 -timeout 60m ./...`, run beside the
four-seat games). 100 packages passed; the compiler for `internal/game` was
killed for memory while the four games were running, so that package was rerun
alone afterwards and passed. 101 packages ok. This round adds no tests, so
`-count=20` doesn't apply.

## Method

- `scripts/pin-heuristic.sh 38a9116dbd` ran in a checkout of `b5ca92bf48`. It compiled unchanged and wasn't committed.
- Decks came from the `work/s82-cards` dump, with its 35 `reversible_card` printings flattened to their front face. All six tables loaded (41,729 cards).
- The box has 4 cores and 15 GB. Heads-up ran first, four at a time, then four-seat, four processes at once. The suite ran after that.

## Reading with strength30–43

- strength39 (145–147 against 144): −7, heads-up 0
- strength40 (149 against 148): 0, heads-up 0
- strength41 (150 against 149): −10, heads-up +2
- strength42 (151–152 against 150): +5, heads-up +2
- strength43 (153–154 against 152): +8, heads-up 0
- **strength44 (155–156 against 154): 0 (−28 to +28), heads-up 0 (−35 to +35)**
