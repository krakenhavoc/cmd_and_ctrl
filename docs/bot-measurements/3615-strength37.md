# #3615 strength37: develop after roll-up 141 against roll-up 139

Measurement only: no code changes. Develop at `86e0720c4` (#9855, after
roll-up 141, #9750, merged 2026-12-28 12:45Z) is measured against develop at
roll-up 139 (`d82f10748`, #9657, merged 08:21Z), with the heuristic pinned at
roll-up 139. The span is roll-ups 140 (#9727) and 141 (#9750) and every PR merged
straight to develop between and around them, 39 commits in all. Eight touch the
bot seat (`aiseat/`): #9720, #9735, #9731, roll-up 140, #9773, #9790, roll-up 141
and #9767. Run on 2026-12-28 UTC, 13:35–15:30.

**Result: no regression.** Four-seat games are exactly even at 288 / 288, which is
0 Elo (−28 to +28). Heads-up is 188 / 196, −7 Elo (−42 to +27). Both intervals
cover 50%. The suite is +10 with 0 new misses. The pile-on at the seat with the
fewest blockers did not move outside its interval. There were no stalls, no draws
and no crashes.

Strength36 asked strength37 to watch the DSC heads-up lineup. The same four
deals went to the pin in both seatings again. They trace to one switch,
`ScryKeepsByRank` (look11-1, in roll-up 140), but on 64 fresh deals the switch
is even (below). Nothing is filed.

## Four-seat (multiplayer): six precon tables, 576 games

`boteval strength --tables precon --no-suite --parallel 1 --seeds 12` ran as four
processes at `--seed` 790784, 790796, 790808 and 790820. That gives fresh deals
790784–790831 at every table (strength36 used 790736–790783), each one played in
both seatings. Every process had `GOMAXPROCS=1` and `GOMEMLIMIT=3000MiB`. There
were 0 stalls and 0 draws. The mean winning turn was 12.4 for both builds.

| deals | develop / RU139 | share (Wilson 95%) | Elo (95%) | pairs (develop both / RU139 both / split) |
|---|---|---|---|---|
| 790784–790795 | 73 / 71 | 50.7% (42.6–58.7) | +5 (−52 to +61) | 2 / 1 / 69 |
| 790796–790807 | 69 / 75 | 47.9% (39.9–56.0) | −14 (−71 to +42) | 1 / 4 / 67 |
| 790808–790819 | 70 / 74 | 48.6% (40.6–56.7) | −10 (−66 to +47) | 1 / 3 / 68 |
| 790820–790831 | 76 / 68 | 52.8% (44.7–60.8) | +19 (−37 to +76) | 6 / 2 / 64 |
| **all** | **288 / 288** | **50.0% (45.9–54.1)** | **0 (−28 to +28)** | 10 / 10 / 268 |

By table, 96 games each. No table is significant.

| table | develop / RU139 | share (Wilson 95%) | Elo (95%) |
|---|---|---|---|
| BLC | 47 / 49 | 49.0% (39.2–58.8) | −7 (−76 to +62) |
| LCC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) |
| MKC | 47 / 49 | 49.0% (39.2–58.8) | −7 (−76 to +62) |
| OTC | 49 / 47 | 51.0% (41.2–60.8) | +7 (−62 to +76) |
| DSC | 49 / 47 | 51.0% (41.2–60.8) | +7 (−62 to +76) |
| M3C | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) |

268 of 288 deals split by seat order. Twenty went to one build in both seatings:
- Develop (10): BLC 790822; MKC 790795, 790829, 790830; OTC 790820; DSC 790785, 790799, 790813, 790823, 790826.
- RU139 (10): BLC 790792, 790802; MKC 790806, 790813, 790816, 790822; DSC 790803, 790804, 790808, 790828.

That is fewer one-sided deals than strength36's 27, and they split 10 to 10.
DSC is 5 to 4 and MKC is 3 to 4.

## Heads-up: 384 games

This is strength23–36's setup with the same deals:
- `boteval arena --seats heuristic,heuristic-pinned`, then the same with the seats swapped.
- Six two-deck lineups: `blc-animated-army`/`blc-family-matters`, `lcc-blood-rites`/`lcc-explorers-of-the-deep`, `mkc-blame-game`/`mkc-deep-clue-sea`, `otc-most-wanted`/`otc-desert-bloom`, `dsc-endless-punishment`/`dsc-miracle-worker` and `m3c-tricky-terrain`/`m3c-graveyard-overdrive`.
- Deals 788000 + 100·lineup + 0–31, lockstep, 40 life, turn budget 60, `--block-grace 0`, `GOMAXPROCS=1`.

Every game was decided. The mean winning turn was 10.2 for develop and 10.1 for
RU139.

| lineup | develop / RU139 | share (Wilson 95%) | Elo (95%) | pairs (develop both / RU139 both / split) |
|---|---|---|---|---|
| BLC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 1 / 1 / 30 |
| LCC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| MKC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| OTC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| DSC | 28 / 36 | 43.8% (32.3–55.9) | −44 (−129 to +41) | 0 / 4 / 28 |
| M3C | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| **all** | **188 / 196** | **49.0% (44.0–53.9)** | **−7 (−42 to +27)** | 1 / 5 / 186 |

186 of 192 deals split by seat order. The one-sided deals are BLC 788001 for
develop, and BLC 788003 and DSC 788404, 788405, 788414 and 788431 for RU139.
The four DSC deals are the same four that strength36 lost to RU138.

### The four DSC deals

I bisected them by re-pinning the heuristic and replaying the four deals in both
seatings (`--no-tally`, 8 games for each pin). Develop's own heuristic stayed
the same throughout. A pin at roll-up 140 (`9962d85ba`) splits all four deals.
Pins at `5c2decf11` (#9735, just before it), `77a742d7d` and roll-up 139 lose
all four. Along roll-up 140's first-parent chain:
- The look11-1 merge (`dec30a187`) splits 788405, 788414 and 788431. That lane is `ScryKeepsByRank` (#9141): a scry or surveil keeps its best card on top, and can send several away.
- The look16-2 merge (`76fb7cb6b`) splits 788404. That lane is `TopReadsMiracle` (#9590): a miracle on top of the library is priced at its miracle cost. `dsc-miracle-worker` is the deck that reaches both switches.

Then I played develop against itself with only `ScryKeepsByRank` off
(`heuristic-without:ScryKeepsByRank`), both seatings, on the DSC lineup:

| deals | develop / develop without `ScryKeepsByRank` | share (Wilson 95%) | Elo (95%) | one-sided (develop / without) |
|---|---|---|---|---|
| 788400–788431 (the strength deals) | 28 / 36 | 43.8% (32.3–55.9) | −44 (−129 to +41) | 0 / 4 (788404, 788405, 788414, 788431) |
| 788432–788495 (fresh) | 63 / 65 | 49.2% (40.7–57.8) | −5 (−65 to +54) | 2 / 3 |
| **all 96 deals** | **91 / 101** | **47.4% (40.5–54.4)** | **−18 (−67 to +31)** | 2 / 7 |

The first row matches develop against the pin exactly. So the whole DSC heads-up
gap comes from that one switch on those 32 deals. On 64 fresh deals it is even.
Four one-sided deals out of four has a two-sided sign-test p of 0.125. Strength36
replayed the same deals, so it is not a second sample. Nothing is filed.

## The suite

`boteval strength --no-games` on `86e0720c4` against the RU139 pin: **2799 / 2988**,
against the pin's 2789 (+10), with **0 new misses**. Targeting is 118 against 115,
judged is 2382 against 2376, and choice is 88 against 87. Combat 97, mana 74 and
multiplayer 40 are equal. 189 misses are known, the same as strength36. The pin
passes none of them.

## Pile-on pressure (#7943, #8030)

This is focus1's `boteval arena --pressure` setup, unchanged:
- Four seats, lockstep, `--rotate`, `--block-grace 0`, turn budget 40, 40 life, `GOMAXPROCS=1`.
- Three lineups × four deck shifts × four rotated games, which is 48 games a split, on seeds `8030000 + 100·lineup + 10·shift + game`.
- The lineups are focus1's L0–L2 from #8030. Shift `s` seats deck `(k+s) mod 4` of the lineup in contestant `k`'s place.
- The watched seat is contestant 0: the heuristic in split A, and `random`, the seat with the fewest blockers, in split B. Under `--rotate` it sits at position `game mod 4`.

Both builds ran here, RU139 from its own checkout. Both have #9642's Old
Stickfingers fix, so neither needed a patch. All 192 games ended normally, with
no stalls. The excess uses strength24–36's formula:
- Count each round that starts with all four seats alive (life above 0 at the round's first turn).
- A seat's loss is its life at the round's start minus its life at the next round's start, or its final life if there is no next round. The later life is clamped at 0, and so is the loss.
- The excess is the watched seat's loss minus the mean of the other three, with a 95% normal interval over rounds.

Dogpiles (three or more seats attacking, all at one seat, in a four-alive round)
come from `boteval pressure --watch 0`.

I reimplemented the excess from that description, and both builds' rows come
from the same script. Its RU139 rows are close to strength36's develop rows
(roll-up 140), but strength36 measured a different commit, so its rows are not
a reproduction check.

| split | build | four-alive rounds | excess on watched, life/round (95%) | life lost watched / other | dogpile rounds (on watched) |
|---|---|---|---|---|---|
| A heuristic | RU139 → develop | 397 → 398 | −0.31 ± 0.46 → −0.25 ± 0.46 | 2.56/2.87 → 2.60/2.86 | 2/140 (0) → 2/142 (0) |
| **B random (fewest blockers)** | RU139 → develop | 367 → 367 | **+2.01 ± 0.63 → +2.12 ± 0.65** | 4.20/2.19 → 4.25/2.13 (1.92× → 1.99×) | **3/105 (3) → 3/102 (3)** |

Between the builds, 43 of the 48 split-B games were identical (same winner, turn
and final life), and 46 had the same winner. Split A had the same counts, 43
and 46. **Roll-ups 140 and 141 left the pile-on within noise.** The weak seat still
loses about 2× an average seat's life each round, and it still takes the same
three dogpiles.

Two develop split-B games, 8030202 and 8030212 (L2, `m3c-creative-energy`),
each have one rejected move. Sphinx of the Revelation's `Pay X {E}` draw was
offered at an X the seat couldn't pay. That is #9906, already filed from seed
8030202. The rejection also stops `boteval pressure` reading the file, which
is #9905. For the dogpile count I removed `runner.rejections` from a copy of
those files. Neither fault is in RU139.

## Games tally

Every run wrote its own lines under [`games-tally/`](games-tally/), in 70 new files:
- 576 strength games.
- 576 heads-up arena games: the 384 above, plus the 192 `ScryKeepsByRank` games.
- 192 pressure games, 96 on each build.

That is 1,344 games in all. The RU139 pressure lines carry the revision
`d82f107486ce`, because that checkout was detached. The 48 bisect replays ran
with `--no-tally` and aren't counted.

## Method

- `scripts/pin-heuristic.sh d82f10748` ran in the checkout of `86e0720c4`. It compiled unchanged and was not committed. The bisect used other pins in a separate checkout.
- Decks came from the `work/s82-cards` dump, with its 35 `reversible_card` printings flattened to their front face. All six tables loaded on both builds.
- The box has 4 cores and 15 GB. Strength ran first, four processes at once. Heads-up and pressure ran next, four at a time, beside the bisect. The suite and the `ScryKeepsByRank` games ran last.

## Reading with strength16–36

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
- strength33 (134–135 and the PRs around them, against 133): +8, heads-up +7
- strength34 (136 and the PRs around it, against 135): +2, heads-up 0
- strength35 (137–138 and the PRs around them, against 136): +12, heads-up +4
- strength36 (139–140 and the PRs around them, against 138): +6, heads-up −11
- **strength37 (140–141 and the PRs around them, against 139): 0 (−28 to +28), heads-up −7 (−42 to +27)**
