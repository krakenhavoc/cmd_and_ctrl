# #3615 strength30: roll-up 130 against roll-up 128

Measurement only: no code changes. Develop at roll-up 130 (`03835e445`, #8694) is
measured against develop at roll-up 128 (`ad95f922e`, #8660), which is
strength29's measured build. The span is roll-ups 129 (#8678) and 130. Run on
2026-12-27 UTC.

**Result: no regression.** Four-seat games are −2 Elo (−31 to +26), heads-up is
exactly even at 192 / 192, and both intervals cover 50%. The suite is +1 with 0
new misses. The pile-on at the seat with the fewest blockers has not changed.

## Four-seat (multiplayer): six precon tables, 576 games

`boteval strength --tables precon --no-suite --parallel 1 --seeds 12` ran as four
processes at `--seed` 790448, 790460, 790472 and 790484. That gives fresh deals
790448–790495 at every table (strength29 used 790400–790447), each one played in
both seatings. Every process had `GOMAXPROCS=1` and `GOMEMLIMIT=3000MiB`. There
were 0 stalls and 0 draws. The mean winning turn was 12.4 for both builds.

| deals | RU130 / RU128 | share (Wilson 95%) | Elo (95%) | pairs (RU130 both / RU128 both / split) |
|---|---|---|---|---|
| 790448–790459 | 71 / 73 | 49.3% (41.3–57.4) | −5 (−61 to +52) | 0 / 1 / 71 |
| 790460–790471 | 71 / 73 | 49.3% (41.3–57.4) | −5 (−61 to +52) | 0 / 1 / 71 |
| 790472–790483 | 72 / 72 | 50.0% (41.9–58.1) | 0 (−56 to +56) | 1 / 1 / 70 |
| 790484–790495 | 72 / 72 | 50.0% (41.9–58.1) | 0 (−56 to +56) | 0 / 0 / 72 |
| **all** | **286 / 290** | **49.7% (45.6–53.7)** | **−2 (−31 to +26)** | 1 / 3 / 284 |

By table, 96 games each. No table is significant.

| table | RU130 / RU128 | share (Wilson 95%) | Elo (95%) |
|---|---|---|---|
| BLC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) |
| LCC | 46 / 50 | 47.9% (38.2–57.8) | −14 (−84 to +55) |
| MKC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) |
| OTC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) |
| DSC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) |
| M3C | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) |

284 of 288 deals split by seat order. Four deals went to one build in both seatings:
- RU128: LCC 790459 and 790476 (both won by `lcc-veloci-ramp-tor` in one seating), and DSC 790468.
- RU130: DSC 790482.

That is too few to file a cause.

## Heads-up: 384 games

This is strength23–29's setup with the same deals:
- `boteval arena --seats heuristic,heuristic-pinned`, then the same with the seats swapped.
- Six two-deck lineups: `blc-animated-army`/`blc-family-matters`, `lcc-blood-rites`/`lcc-explorers-of-the-deep`, `mkc-blame-game`/`mkc-deep-clue-sea`, `otc-most-wanted`/`otc-desert-bloom`, `dsc-endless-punishment`/`dsc-miracle-worker` and `m3c-tricky-terrain`/`m3c-graveyard-overdrive`.
- Deals 788000 + 100·lineup + 0–31, lockstep, 40 life, turn budget 60, `--block-grace 0`, `GOMAXPROCS=1`.

Every game was decided. The mean winning turn was 10.0 for both builds.

| lineup | RU130 / RU128 | share (Wilson 95%) | Elo (95%) | pairs (RU130 both / RU128 both / split) |
|---|---|---|---|---|
| BLC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| LCC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| MKC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| OTC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| DSC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| M3C | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| **all** | **192 / 192** | **50.0% (45.0–55.0)** | **0 (−35 to +35)** | 0 / 0 / 192 |

Every one of the 192 deals split by seat order. strength29 had RU128 at 188 / 196
against RU123, with 10 one-sided deals. Here the two builds play every heads-up
deal alike.

## The suite

`boteval strength --no-games` on `03835e445` against the RU128 pin: **2760 / 2956**,
against the pin's 2759 (+1), with **0 new misses**. Choice is 86 against 85.
Combat 94, targeting 111, mana 73, multiplayer 40 and judged 2356 are equal. 196
misses are known.

## Pile-on pressure (#7943, #8030)

This is focus1's `boteval arena --pressure` setup, unchanged:
- Four seats, lockstep, `--rotate`, `--block-grace 0`, turn budget 40, 40 life, `GOMAXPROCS=1`.
- Three lineups × four deck shifts × four rotated games, which is 48 games a split, on seeds `8030000 + 100·lineup + 10·shift + game`.
- The watched seat is contestant 0: the heuristic in split A, and `random`, the seat with the fewest blockers, in split B.

Both builds ran here, RU128 from its own checkout. All 192 games ended normally.
The excess uses strength24–29's formula:
- Count each round that starts with all four seats alive.
- A seat's loss is its life at the round's start minus its life at the next round's start, or its final life if there is no next round. The later life is clamped at 0, and so is the loss.
- The excess is the watched seat's loss minus the mean of the other three, with a 95% normal interval over rounds.

Dogpiles (three or more seats attacking, all at one seat, in a four-alive round)
come from `boteval pressure --watch 0`.

| split | build | four-alive rounds | excess on watched, life/round (95%) | life lost watched / other | dogpile rounds (on watched) |
|---|---|---|---|---|---|
| A heuristic | RU128 → RU130 | 393 → 394 | −0.04 ± 0.48 → +0.03 ± 0.48 | 2.87/2.91 → 2.92/2.89 | 2/141 (2) → 3/139 (2) |
| **B random (fewest blockers)** | RU128 → RU130 | 362 → 362 | **+1.75 ± 0.62 → +1.75 ± 0.62** | 3.91/2.16 → 3.91/2.16 (1.81× → 1.81×) | **3/97 (3) → 3/97 (3)** |

My RU128 rerun reproduced strength29's RU128 rows exactly. In split B, 47 of the 48
games were identical on both builds (same winner, turn and final life), and 47
had the same winner. In split A the counts were 44 and 47. RU130's extra split A
dogpile is seed 8030020, round 9, at watched+3 (not the watched seat).
**Roll-ups 129–130 left the pile-on where spread2 put it.** The weak seat still
loses about 1.8× an average seat's life each round, and dogpiles stay at 3.

## Games tally

The RU130 runs wrote their own lines under [`games-tally/`](games-tally/): 576
strength games, 384 heads-up arena games and 96 pressure games. The RU128 build
predates the tally (#8662 landed in roll-up 130), so its 96 pressure games are
one hand-written file, `20261227T102138Z-arena-pressure-c7276d98.csv`. That is
1,152 games in all.

## Method

- `scripts/pin-heuristic.sh ad95f922e` ran in a scratch worktree of `03835e445`. It compiled unchanged and was not committed.
- Decks came from the `work/s82-cards` dump, with its 35 `reversible_card` printings flattened to their front face. All six tables loaded on both builds.
- The box has 4 cores and 15 GB. Strength ran first, four processes at once. Heads-up and pressure ran four at a time after that, and the suite ran last.

## Reading with strength16–29

Measured four-seat Elo for each span:
- strength16: +14
- strength17: +19
- strength18: −3
- strength19: +5
- strength20: −2
- strength21: −4
- strength22 (95–102 against 94): +10
- strength23 (103–105 against 102): +11
- strength24 (106–110 against 105): −4
- strength25 (111–114 against 110): −11
- strength26 (115–118 against 114): −2
- strength27 (119–123 against 118): +4
- strength28 (124–126 against 123): +5, heads-up 0
- strength29 (124–128 against 123): +16, heads-up −7
- **strength30 (129–130 against 128): −2 (−31 to +26), heads-up 0 (−35 to +35)**
