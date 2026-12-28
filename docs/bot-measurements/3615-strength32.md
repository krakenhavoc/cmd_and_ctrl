# #3615 strength32: develop after roll-up 134 against roll-up 133

Measurement only: no code changes. Develop at `699756ee8` (#9020) is measured
against develop at roll-up 133 (`480f7c78f`, #8745), with the heuristic pinned at
roll-up 133. The span is roll-up 134 (#8806) plus every PR merged straight to
develop since, 73 commits in all. Eleven of those PRs touch the heuristic or its
rules layer: #8905, #8940, #8936, #8954, #9009, #9016, #9053, #9060, #9079, #9083
and #9020. The measurement was meant to run after roll-up 135 (#8938). That PR
had not merged three hours after this run started: it went dirty twice and was
rebased, and its checks failed or were cancelled. So, as the prompt says to,
this measures develop HEAD. Run on 2026-12-27 UTC.

**Result: no regression.** Four-seat games are 292 / 283, which is +5 Elo
(−23 to +34). Heads-up is +5 Elo (−29 to +40). Both intervals cover 50%. The
suite is +7 with 0 new misses. The pile-on at the seat with the fewest blockers
moved inside its interval. **One four-seat game stalled at the 10-minute wall,
and it reproduces.** It is filed as #9254.

## Four-seat (multiplayer): six precon tables, 576 games

`boteval strength --tables precon --no-suite --parallel 1 --seeds 12` ran as four
processes at `--seed` 790544, 790556, 790568 and 790580. That gives fresh deals
790544–790591 at every table (strength31 used 790496–790543), each one played in
both seatings. Every process had `GOMAXPROCS=1` and `GOMEMLIMIT=3000MiB`. There
was 1 stall (a draw), and no other draws. The mean winning turn was 12.4 for
develop and 12.6 for RU133.

| deals | develop / RU133 | share (Wilson 95%) | Elo (95%) | pairs (develop both / RU133 both / split) |
|---|---|---|---|---|
| 790544–790555 | 74 / 69 | 51.7% (43.6–59.8) | +12 (−45 to +69) | 6 / 4 / 61 |
| 790556–790567 | 72 / 72 | 50.0% (41.9–58.1) | 0 (−56 to +56) | 4 / 4 / 64 |
| 790568–790579 | 77 / 67 | 53.5% (45.3–61.4) | +24 (−32 to +81) | 8 / 3 / 61 |
| 790580–790591 | 69 / 75 | 47.9% (39.9–56.0) | −14 (−71 to +42) | 6 / 9 / 57 |
| **all** | **292 / 283** | **50.8% (46.7–54.9)** | **+5 (−23 to +34)** | 24 / 20 / 243 |

The first block's pairs add up to 71, not 72: the stalled deal is the one deal
with a draw.

By table, 96 games each, or 95 at LCC. No table is significant.

| table | develop / RU133 | share (Wilson 95%) | Elo (95%) |
|---|---|---|---|
| BLC | 49 / 47 | 51.0% (41.2–60.8) | +7 (−62 to +76) |
| LCC | 51 / 44 | 53.7% (43.7–63.4) | +26 (−44 to +95) |
| MKC | 51 / 45 | 53.1% (43.2–62.8) | +22 (−47 to +91) |
| OTC | 47 / 49 | 49.0% (39.2–58.8) | −7 (−76 to +62) |
| DSC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) |
| M3C | 46 / 50 | 47.9% (38.2–57.8) | −14 (−84 to +55) |

243 of 288 deals split by seat order. Forty-four went to one build in both
seatings: 24 to develop and 20 to RU133. That is more than strength31's 16,
which is what a span with eleven heuristic PRs would be expected to do.
- Develop: MKC 790550, 790551, 790563, 790564, 790579 and 790583 (`mkc-deadly-disguise` won one seating of all six, and `mkc-blame-game` won the other seating of five); OTC 790546, 790554, 790562, 790570, 790579 and 790584; LCC 790569, 790576, 790581, 790584 and 790589 (`lcc-blood-rites` won one seating of four); BLC 790560, 790568, 790569 and 790573 (`blc-peace-offering` won one seating of each); M3C 790552 and 790590; DSC 790552.
- RU133: OTC 790550, 790558, 790559, 790577, 790578, 790589 and 790591 (`otc-desert-bloom` won one seating of six); M3C 790550, 790551, 790583 and 790589 (`m3c-tricky-terrain` won one seating of each); BLC 790553, 790557 and 790581; MKC 790566, 790586 and 790590 (`mkc-deadly-disguise` won one seating of each); LCC 790585 and 790588; DSC 790578.

The OTC table cuts both ways: six deals went to develop and seven to RU133. No deck stands out enough to
file a cause.

### The stall (#9254)

LCC deal 790545, `swapped=false`, hit the 10-minute wall at turn 12. Today's
heuristic held `lcc-blood-rites` and `lcc-ahoy-mateys`. The other seating of the
deal ended normally at turn 12.

A rerun at `--seeds 2 --seed 790544` stalled the same game at the same turn, and
the other 23 games matched the first run. So the stall is the code, not the box.
It also reproduces on that one table alone (the command is in #9254).

Nothing is waiting: the process holds a whole core at 2.6 GB. A goroutine dump
puts today's heuristic in `tapOfferAnswer` → `offeredTapCost` → `tapKeepExtra`.
That path runs the crack-back read twice for every choice `Rank` prices, and each
read solves `crackThrough`'s max-weight matching on about 250 creatures against
about 250. #8639 cached that kind of repeated work in the attack and hold paths,
but not this one. The draw is left out of the share, as `boteval strength` leaves
it out.

## Heads-up: 384 games

This is strength23–31's setup with the same deals:
- `boteval arena --seats heuristic,heuristic-pinned`, then the same with the seats swapped.
- Six two-deck lineups: `blc-animated-army`/`blc-family-matters`, `lcc-blood-rites`/`lcc-explorers-of-the-deep`, `mkc-blame-game`/`mkc-deep-clue-sea`, `otc-most-wanted`/`otc-desert-bloom`, `dsc-endless-punishment`/`dsc-miracle-worker` and `m3c-tricky-terrain`/`m3c-graveyard-overdrive`.
- Deals 788000 + 100·lineup + 0–31, lockstep, 40 life, turn budget 60, `--block-grace 0`, `GOMAXPROCS=1`.

Every game was decided. The mean winning turn was 10.0 for develop and 9.9 for
RU133.

| lineup | develop / RU133 | share (Wilson 95%) | Elo (95%) | pairs (develop both / RU133 both / split) |
|---|---|---|---|---|
| BLC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| LCC | 33 / 31 | 51.6% (39.6–63.4) | +11 (−73 to +95) | 1 / 0 / 31 |
| MKC | 33 / 31 | 51.6% (39.6–63.4) | +11 (−73 to +95) | 1 / 0 / 31 |
| OTC | 33 / 31 | 51.6% (39.6–63.4) | +11 (−73 to +95) | 4 / 3 / 25 |
| DSC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| M3C | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 2 / 2 / 28 |
| **all** | **195 / 189** | **50.8% (45.8–55.7)** | **+5 (−29 to +40)** | 8 / 5 / 179 |

179 of 192 deals split by seat order. The thirteen one-sided deals:
- Develop: LCC 788106, MKC 788202, OTC 788310, 788311, 788320 and 788322, and M3C 788528 and 788530.
- RU133: OTC 788314, 788316 and 788319, and M3C 788522 and 788525.

Strength31 had four one-sided deals. Most of the new ones are at OTC, and they
go both ways.

## The suite

`boteval strength --no-games` on `699756ee8` against the RU133 pin: **2768 / 2959**,
against the pin's 2761 (+7), with **0 new misses**. Judged is 2362 against 2358,
combat is 96 against 94, and choice is 86 against 85. Targeting 111, mana 73 and
multiplayer 40 are equal. 191 misses are known (strength31 listed 194).

## Pile-on pressure (#7943, #8030)

This is focus1's `boteval arena --pressure` setup, unchanged:
- Four seats, lockstep, `--rotate`, `--block-grace 0`, turn budget 40, 40 life, `GOMAXPROCS=1`.
- Three lineups × four deck shifts × four rotated games, which is 48 games a split, on seeds `8030000 + 100·lineup + 10·shift + game`.
- The lineups are focus1's L0–L2 from #8030. Shift `s` seats deck `(k+s) mod 4` of the lineup in contestant `k`'s place.
- The watched seat is contestant 0: the heuristic in split A, and `random`, the seat with the fewest blockers, in split B. Under `--rotate` it sits at position `game mod 4`.

Both builds ran here, RU133 from its own checkout. All 192 games ended normally,
with no stalls. The excess uses strength24–31's formula:
- Count each round that starts with all four seats alive.
- A seat's loss is its life at the round's start minus its life at the next round's start, or its final life if there is no next round. The later life is clamped at 0, and so is the loss.
- The excess is the watched seat's loss minus the mean of the other three, with a 95% normal interval over rounds.

Dogpiles (three or more seats attacking, all at one seat, in a four-alive round)
come from `boteval pressure --watch 0`.

| split | build | four-alive rounds | excess on watched, life/round (95%) | life lost watched / other | dogpile rounds (on watched) |
|---|---|---|---|---|---|
| A heuristic | RU133 → develop | 392 → 390 | −0.07 ± 0.48 → −0.24 ± 0.45 | 2.83/2.90 → 2.63/2.87 | 3/140 (2) → 1/132 (1) |
| **B random (fewest blockers)** | RU133 → develop | 364 → 371 | **+1.75 ± 0.62 → +1.90 ± 0.64** | 3.93/2.17 → 4.05/2.15 (1.81× → 1.88×) | **3/101 (3) → 3/104 (3)** |

My RU133 rows match strength31's develop (`ab4f50e11`) rows in both splits:
rounds, excess and life lost. Between the builds, 18 of the 48 split-B games were
identical (same winner, turn and final life), and 36 had the same winner. In
split A the counts were 12 and 37. **Roll-up 134 and the PRs after it left the
pile-on within noise.** The weak seat still loses about 1.9× an average seat's
life each round, and dogpiles stay at 3.

## Games tally

Every run wrote its own lines under [`games-tally/`](games-tally/): 576 strength
games, 384 heads-up arena games and 192 pressure games (96 on each build). That
is 1,152 games in all. The RU133 pressure lines carry the revision `480f7c78f239`,
because that checkout was detached. The two stall reruns (24 and 4 games) and a
12-game probe ran with `--no-tally`, because they are diagnosis, not measurement.

## Method

- `scripts/pin-heuristic.sh 480f7c78f` ran in the checkout of `699756ee8`. It compiled unchanged and was not committed.
- Decks came from the `work/s82-cards` dump, with its 35 `reversible_card` printings flattened to their front face. All six tables loaded on both builds.
- The box has 4 cores and 15 GB. The RU133 pressure ran first, while the roll-up was awaited. Strength ran next, four processes at once, then heads-up three at a time. Develop's pressure and the suite ran last.

## Reading with strength16–31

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
- strength30 (129–130 against 128): −2, heads-up 0
- strength31 (131–133 and seven PRs, against 130): 0, heads-up −4
- **strength32 (134 and the PRs after it, against 133): +5 (−23 to +34), heads-up +5 (−29 to +40)**
