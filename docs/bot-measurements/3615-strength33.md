# #3615 strength33: develop after roll-up 135 against roll-up 133

Measurement only: no code changes. Develop at `4220ba930` (#9395) is measured
against develop at roll-up 133 (`480f7c78f`, #8745), with the heuristic pinned at
roll-up 133. The span is roll-up 134 (#8806), roll-up 135 (#8938, merged
2026-12-28 00:08Z) and every PR merged straight to develop between and after
them, 86 commits in all. Strength32 measured the first 36 of those commits, up to
`699756ee8`. Of the 50 commits since, ten touch the heuristic or its rules layer:
#9152, #9156, #9200, #9246, #9201, #9335, #9346, roll-up 135, #9380 and #9393.
The four PRs merged after roll-up 135 (#9379, #9380, #9393, #9395) had merged
before this run started, so develop HEAD includes them. Run on 2026-12-28 UTC.

**Result: no regression.** Four-seat games are 294 / 281, which is +8 Elo
(−21 to +36). Heads-up is +7 Elo (−27 to +42). Both intervals cover 50%. The
suite is +13 with 0 new misses. The pile-on at the seat with the fewest blockers
did not move outside its interval. **One four-seat game stalled at the 10-minute
wall, and it reproduces.** Its cause is #9254's, and this time the pinned seat
holds it.

## Four-seat (multiplayer): six precon tables, 576 games

`boteval strength --tables precon --no-suite --parallel 1 --seeds 12` ran as four
processes at `--seed` 790592, 790604, 790616 and 790628. That gives fresh deals
790592–790639 at every table (strength32 used 790544–790591), each one played in
both seatings. Every process had `GOMAXPROCS=1` and `GOMEMLIMIT=3000MiB`. There
was 1 stall (a draw), and no other draws. The mean winning turn was 12.5 for
develop and 12.3 for RU133.

| deals | develop / RU133 | share (Wilson 95%) | Elo (95%) | pairs (develop both / RU133 both / split) |
|---|---|---|---|---|
| 790592–790603 | 74 / 70 | 51.4% (43.3–59.4) | +10 (−47 to +66) | 6 / 4 / 62 |
| 790604–790615 | 68 / 76 | 47.2% (39.2–55.3) | −19 (−76 to +37) | 5 / 9 / 58 |
| 790616–790627 | 78 / 66 | 54.2% (46.0–62.1) | +29 (−28 to +86) | 14 / 8 / 50 |
| 790628–790639 | 74 / 69 | 51.7% (43.6–59.8) | +12 (−45 to +69) | 10 / 7 / 54 |
| **all** | **294 / 281** | **51.1% (47.1–55.2)** | **+8 (−21 to +36)** | 35 / 28 / 224 |

The last block's pairs add up to 71, not 72: the stalled deal is the one deal
with a draw.

By table, 96 games each, or 95 at LCC. No table is significant.

| table | develop / RU133 | share (Wilson 95%) | Elo (95%) |
|---|---|---|---|
| BLC | 50 / 46 | 52.1% (42.2–61.8) | +14 (−55 to +84) |
| LCC | 48 / 47 | 50.5% (40.6–60.4) | +4 (−66 to +73) |
| MKC | 46 / 50 | 47.9% (38.2–57.8) | −14 (−84 to +55) |
| OTC | 51 / 45 | 53.1% (43.2–62.8) | +22 (−47 to +91) |
| DSC | 47 / 49 | 49.0% (39.2–58.8) | −7 (−76 to +62) |
| M3C | 52 / 44 | 54.2% (44.2–63.8) | +29 (−40 to +98) |

224 of 288 deals split by seat order. Sixty-three went to one build in both
seatings: 35 to develop and 28 to RU133. That is more than strength32's 44, as a
span with more heuristic PRs would be expected to do, and it goes both ways.
- Develop: BLC 790598, 790599, 790603, 790615, 790616, 790618, 790620, 790621 and 790635 (`blc-peace-offering` won one seating of eight); M3C 790619, 790620, 790624, 790628, 790629, 790630, 790632, 790633 and 790638 (`m3c-tricky-terrain` won one seating of six); OTC 790599, 790600, 790617, 790622, 790624, 790626, 790627, 790629 and 790639 (`otc-desert-bloom` won one seating of eight); MKC 790594, 790608 and 790619; LCC 790608, 790615 and 790631 (`lcc-blood-rites` won one seating of each); DSC 790612 and 790619.
- RU133: BLC 790604, 790607, 790608, 790609, 790613, 790626 and 790636 (`blc-squirreled-away` won one seating of five); OTC 790601, 790603, 790605, 790616, 790618 and 790632; MKC 790593, 790624, 790632, 790633 and 790639; M3C 790599, 790614, 790623, 790626 and 790637; DSC 790608, 790615 and 790617 (`dsc-endless-punishment` won one seating of each); LCC 790616 and 790634.

BLC and OTC cut both ways: nine deals each went to develop, and seven and six to
RU133. No deck stands out enough to file a cause.

### The stall (#9254 again)

LCC deal 790630, `swapped=false`, hit the 10-minute wall at turn 11. Today's
heuristic held `lcc-blood-rites` and `lcc-ahoy-mateys`, the same seating as
strength32's stall at 790545. The other seating of the deal ended normally at
turn 11.

It reproduces. It needs the same `--seed` base, because a game's shuffles follow
the run's base seed and not only the deal's:

```
GOMAXPROCS=1 boteval strength --dump <dump> \
  --tables "lcc-blood-rites,lcc-explorers-of-the-deep,lcc-ahoy-mateys,lcc-veloci-ramp-tor" \
  --no-suite --parallel 1 --seeds 3 --seed 790628 --no-tally
```

Games 1–4 match the first run, and game 5 (790630, `swapped=false`) stalls. The
process holds a whole core at 2.8 GB. Three SIGQUITs, three to six minutes into
game 5, all show one decision loop:
- One catches the engine resolving Charismatic Conqueror's "they may tap
  it; if they don't, create a Vampire" for one more creature on a board this wide.
- Two catch the **pinned** heuristic in `tapOfferAnswer` →
  `offeredTapCost` → `tapKeepExtra` → `crackBackThreatSkip` → `crackBackRead` →
  `crackThrough` → `maxWeightMatching`. That is #9254's path, in the frozen copy.

So it is not a new cause. Each Conqueror offer is a tap-offer the opponent prices,
and both builds run the crack-back matching twice for every choice. #9254's fix
will reach the pin only when the pin moves past it. Until then, a precon run can
stall at LCC in either seat. The draw is left out of the share, as
`boteval strength` leaves it out.

## Heads-up: 384 games

This is strength23–32's setup with the same deals:
- `boteval arena --seats heuristic,heuristic-pinned`, then the same with the seats swapped.
- Six two-deck lineups: `blc-animated-army`/`blc-family-matters`, `lcc-blood-rites`/`lcc-explorers-of-the-deep`, `mkc-blame-game`/`mkc-deep-clue-sea`, `otc-most-wanted`/`otc-desert-bloom`, `dsc-endless-punishment`/`dsc-miracle-worker` and `m3c-tricky-terrain`/`m3c-graveyard-overdrive`.
- Deals 788000 + 100·lineup + 0–31, lockstep, 40 life, turn budget 60, `--block-grace 0`, `GOMAXPROCS=1`.

Every game was decided. The mean winning turn was 10.0 for develop and 9.8 for
RU133.

| lineup | develop / RU133 | share (Wilson 95%) | Elo (95%) | pairs (develop both / RU133 both / split) |
|---|---|---|---|---|
| BLC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| LCC | 33 / 31 | 51.6% (39.6–63.4) | +11 (−73 to +95) | 1 / 0 / 31 |
| MKC | 33 / 31 | 51.6% (39.6–63.4) | +11 (−73 to +95) | 1 / 0 / 31 |
| OTC | 33 / 31 | 51.6% (39.6–63.4) | +11 (−73 to +95) | 4 / 3 / 25 |
| DSC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| M3C | 33 / 31 | 51.6% (39.6–63.4) | +11 (−73 to +95) | 2 / 1 / 29 |
| **all** | **196 / 188** | **51.0% (46.1–56.0)** | **+7 (−27 to +42)** | 8 / 4 / 180 |

180 of 192 deals split by seat order. The twelve one-sided deals:
- Develop: LCC 788106, MKC 788202, OTC 788310, 788311, 788320 and 788322, and M3C 788528 and 788530.
- RU133: OTC 788314, 788316 and 788319, and M3C 788525.

These are strength32's thirteen less M3C 788522, which now splits. Heads-up is
almost the same games as strength32's: the span's new PRs barely reach a
two-player table.

## The suite

`boteval strength --no-games` on `4220ba930` against the RU133 pin: **2775 / 2964**,
against the pin's 2762 (+13), with **0 new misses**. Judged is 2365 against 2358,
combat is 97 against 94, and choice is 88 against 85. Targeting 111, mana 74 and
multiplayer 40 are equal. 189 misses are known (strength32 listed 191).

## Pile-on pressure (#7943, #8030)

This is focus1's `boteval arena --pressure` setup, unchanged:
- Four seats, lockstep, `--rotate`, `--block-grace 0`, turn budget 40, 40 life, `GOMAXPROCS=1`.
- Three lineups × four deck shifts × four rotated games, which is 48 games a split, on seeds `8030000 + 100·lineup + 10·shift + game`.
- The lineups are focus1's L0–L2 from #8030. Shift `s` seats deck `(k+s) mod 4` of the lineup in contestant `k`'s place.
- The watched seat is contestant 0: the heuristic in split A, and `random`, the seat with the fewest blockers, in split B. Under `--rotate` it sits at position `game mod 4`.

Both builds ran here, RU133 from its own checkout. All 192 games ended normally,
with no stalls. The excess uses strength24–32's formula:
- Count each round that starts with all four seats alive.
- A seat's loss is its life at the round's start minus its life at the next round's start, or its final life if there is no next round. The later life is clamped at 0, and so is the loss.
- The excess is the watched seat's loss minus the mean of the other three, with a 95% normal interval over rounds.

Dogpiles (three or more seats attacking, all at one seat, in a four-alive round)
come from `boteval pressure --watch 0`.

| split | build | four-alive rounds | excess on watched, life/round (95%) | life lost watched / other | dogpile rounds (on watched) |
|---|---|---|---|---|---|
| A heuristic | RU133 → develop | 392 → 395 | −0.07 ± 0.48 → −0.07 ± 0.47 | 2.83/2.90 → 2.70/2.77 | 3/140 (2) → 1/144 (0) |
| **B random (fewest blockers)** | RU133 → develop | 364 → 365 | **+1.75 ± 0.62 → +1.83 ± 0.65** | 3.93/2.17 → 4.05/2.23 (1.81× → 1.82×) | **3/101 (3) → 3/105 (3)** |

My RU133 rows match strength32's RU133 rows in both splits: rounds, excess, life
lost and dogpiles. Between the builds, 9 of the 48 split-B games were identical
(same winner, turn and final life), and 30 had the same winner. In split A the
counts were 5 and 28, fewer than strength32's 12 and 37: the new PRs reach more
four-seat games. **Roll-up 135 and the PRs around it left the pile-on within
noise.** The weak seat still loses about 1.8× an average seat's life each round,
and its three dogpiles are the same three games (8030020, 8030103 and 8030233) on
both builds.

## Games tally

Every run wrote its own lines under [`games-tally/`](games-tally/): 576 strength
games, 384 heads-up arena games and 192 pressure games (96 on each build). That
is 1,152 games in all. The RU133 pressure lines carry the revision `480f7c78f239`,
because that checkout was detached. The stall reruns (one 6-game repro, two
copies stopped by SIGQUIT, and two probes that showed the base seed matters) ran
with `--no-tally`, because they are diagnosis, not measurement.

## Method

- `scripts/pin-heuristic.sh 480f7c78f` ran in the checkout of `4220ba930`. It compiled unchanged and was not committed.
- Decks came from the `work/s82-cards` dump, with its 35 `reversible_card` printings flattened to their front face. All six tables loaded on both builds.
- The box has 4 cores and 15 GB. Strength ran first, four processes at once, then heads-up and the pressure runs, at most four processes at a time. The stall diagnosis and the suite ran last.

## Reading with strength16–32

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
- strength32 (134 and the PRs after it, against 133): +5, heads-up +5
- **strength33 (134–135 and the PRs around them, against 133): +8 (−21 to +36), heads-up +7 (−27 to +42)**

Strength32 and strength33 share their pin and their heads-up deals, but not their
four-seat deals. Read together they say the same thing: from roll-up 133 to
develop after roll-up 135 the bot is a few Elo stronger at most, and not
measurably weaker.
