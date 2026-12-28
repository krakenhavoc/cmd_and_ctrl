# #3615 strength35: develop after roll-up 138 against roll-up 136

Measurement only: no code changes. Develop at `8a659e1f4` (roll-up 138, #9619,
merged 2026-12-28 06:00Z) is measured against develop at roll-up 136
(`be41a4663`, #9443, merged 02:05Z), with the heuristic pinned at roll-up 136.
The span is roll-ups 137 (#9544) and 138 (#9619) and every PR merged straight
to develop between and around them, 24 commits in all. Nine touch the bot seat
(`aiseat/`): #9433, #9432, #9392, #9543, #9556, #9551, #9533, roll-up 137 and
roll-up 138. Strength34's develop build (`9ba6824bd`) already had #9433, #9432
and #9392. Run on 2026-12-28 UTC, 06:35–08:04.

**Result: no regression.** Four-seat games are 298 / 278, which is +12 Elo
(−16 to +40). Heads-up is 194 / 190, +4 Elo (−31 to +38). Both intervals cover
50%. The suite is +4 with 0 new misses. The pile-on at the seat with the fewest
blockers did not move outside its interval. There were no stalls, no draws and
no crashes.

## The #9584 patch

#9584 (Old Stickfingers' CDA reads its own power and overflows the stack) is
still open on develop; its fix is queued as `feat/bot-r11-look16-1` and isn't in
roll-up 138. Strength34 lost three processes to it at the DSC table. So both
checkouts here carried that branch's one-line change to `old_stickfingers.go`,
local and not committed: the CDA counts the creature cards in its controller's
graveyard with `effects.CreatureCardsInGraveyard` and reads no power. It is in
the engine, so both seats play under it, and it changes no count. Roll-up 136
has the loop as well (#9215 merged before it), so its pressure checkout was
patched the same way.

## Four-seat (multiplayer): six precon tables, 576 games

`boteval strength --tables precon --no-suite --parallel 1 --seeds 12` ran as four
processes at `--seed` 790688, 790700, 790712 and 790724. That gives fresh deals
790688–790735 at every table (strength34 used 790640–790687), each one played in
both seatings. Every process had `GOMAXPROCS=1` and `GOMEMLIMIT=3000MiB`. There
were 0 stalls and 0 draws. The mean winning turn was 12.7 for develop and 12.7
for RU136.

| deals | develop / RU136 | share (Wilson 95%) | Elo (95%) | pairs (develop both / RU136 both / split) |
|---|---|---|---|---|
| 790688–790699 | 72 / 72 | 50.0% (41.9–58.1) | 0 (−56 to +56) | 9 / 9 / 54 |
| 790700–790711 | 78 / 66 | 54.2% (46.0–62.1) | +29 (−28 to +86) | 8 / 2 / 62 |
| 790712–790723 | 78 / 66 | 54.2% (46.0–62.1) | +29 (−28 to +86) | 8 / 2 / 62 |
| 790724–790735 | 70 / 74 | 48.6% (40.6–56.7) | −10 (−66 to +47) | 3 / 5 / 64 |
| **all** | **298 / 278** | **51.7% (47.7–55.8)** | **+12 (−16 to +40)** | 28 / 18 / 242 |

The two middle blocks have the same totals by chance: their deals and their
one-sided pairs differ (below).

By table, 96 games each. No table is significant.

| table | develop / RU136 | share (Wilson 95%) | Elo (95%) |
|---|---|---|---|
| BLC | 50 / 46 | 52.1% (42.2–61.8) | +14 (−55 to +84) |
| LCC | 50 / 46 | 52.1% (42.2–61.8) | +14 (−55 to +84) |
| MKC | 50 / 46 | 52.1% (42.2–61.8) | +14 (−55 to +84) |
| OTC | 50 / 46 | 52.1% (42.2–61.8) | +14 (−55 to +84) |
| DSC | 52 / 44 | 54.2% (44.2–63.8) | +29 (−40 to +98) |
| M3C | 46 / 50 | 47.9% (38.2–57.8) | −14 (−84 to +55) |

242 of 288 deals split by seat order. 46 went to one build in both seatings:
- Develop (28): BLC 790689, 790706, 790713, 790717; LCC 790688, 790689, 790706, 790714, 790733; MKC 790689, 790696, 790698; OTC 790692, 790694, 790699, 790715, 790721, 790723, 790729, 790733; DSC 790702, 790703, 790704, 790705, 790718, 790720; M3C 790700, 790701.
- RU136 (18): BLC 790709, 790728; LCC 790694, 790697, 790735; MKC 790688; OTC 790688, 790689, 790691, 790695, 790709, 790727; DSC 790719, 790734; M3C 790691, 790696, 790715, 790725.

That is more one-sided deals than strength34's 10, because this span holds
two roll-ups of heuristic changes rather than one. They lean to develop, 28 to
18, and no table's lean is significant, so there is nothing to file.

## Heads-up: 384 games

This is strength23–34's setup with the same deals:
- `boteval arena --seats heuristic,heuristic-pinned`, then the same with the seats swapped.
- Six two-deck lineups: `blc-animated-army`/`blc-family-matters`, `lcc-blood-rites`/`lcc-explorers-of-the-deep`, `mkc-blame-game`/`mkc-deep-clue-sea`, `otc-most-wanted`/`otc-desert-bloom`, `dsc-endless-punishment`/`dsc-miracle-worker` and `m3c-tricky-terrain`/`m3c-graveyard-overdrive`.
- Deals 788000 + 100·lineup + 0–31, lockstep, 40 life, turn budget 60, `--block-grace 0`, `GOMAXPROCS=1`.

Every game was decided. The mean winning turn was 10.0 for both builds.

| lineup | develop / RU136 | share (Wilson 95%) | Elo (95%) | pairs (develop both / RU136 both / split) |
|---|---|---|---|---|
| BLC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| LCC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| MKC | 31 / 33 | 48.4% (36.6–60.4) | −11 (−95 to +73) | 0 / 1 / 31 |
| OTC | 33 / 31 | 51.6% (39.6–63.4) | +11 (−73 to +95) | 1 / 0 / 31 |
| DSC | 34 / 30 | 53.1% (41.1–64.8) | +22 (−63 to +106) | 2 / 0 / 30 |
| M3C | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| **all** | **194 / 190** | **50.5% (45.5–55.5)** | **+4 (−31 to +38)** | 3 / 1 / 188 |

188 of 192 deals split by seat order. The one-sided deals are OTC 788314 and
DSC 788405 and 788411 for develop, and MKC 788228 for RU136.

## The suite

`boteval strength --no-games` on `8a659e1f4` against the RU136 pin: **2787 / 2975**,
against the pin's 2783 (+4), with **0 new misses**. Judged is 2377 against 2374,
and choice is 88 against 87. Combat 97, targeting 111, mana 74 and multiplayer 40
are equal. 188 misses are known, against strength34's 189.

## Pile-on pressure (#7943, #8030)

This is focus1's `boteval arena --pressure` setup, unchanged:
- Four seats, lockstep, `--rotate`, `--block-grace 0`, turn budget 40, 40 life, `GOMAXPROCS=1`.
- Three lineups × four deck shifts × four rotated games, which is 48 games a split, on seeds `8030000 + 100·lineup + 10·shift + game`.
- The lineups are focus1's L0–L2 from #8030. Shift `s` seats deck `(k+s) mod 4` of the lineup in contestant `k`'s place. L0 includes `dsc-death-toll`, so both builds ran with the patch above.
- The watched seat is contestant 0: the heuristic in split A, and `random`, the seat with the fewest blockers, in split B. Under `--rotate` it sits at position `game mod 4`.

Both builds ran here, RU136 from its own checkout. All 192 games ended normally,
with no stalls. The excess uses strength24–34's formula:
- Count each round that starts with all four seats alive.
- A seat's loss is its life at the round's start minus its life at the next round's start, or its final life if there is no next round. The later life is clamped at 0, and so is the loss.
- The excess is the watched seat's loss minus the mean of the other three, with a 95% normal interval over rounds.

Dogpiles (three or more seats attacking, all at one seat, in a four-alive round)
come from `boteval pressure --watch 0`.

| split | build | four-alive rounds | excess on watched, life/round (95%) | life lost watched / other | dogpile rounds (on watched) |
|---|---|---|---|---|---|
| A heuristic | RU136 → develop | 395 → 397 | −0.07 ± 0.47 → −0.27 ± 0.48 | 2.70/2.77 → 2.62/2.89 | 1/144 (0) → 2/137 (0) |
| **B random (fewest blockers)** | RU136 → develop | 364 → 365 | **+1.92 ± 0.66 → +2.00 ± 0.65** | 4.13/2.20 → 4.17/2.17 (1.87× → 1.92×) | **3/106 (3) → 3/105 (3)** |

Between the builds, 21 of the 48 split-B games were identical (same winner, turn
and final life), and 39 had the same winner. In split A the counts were 19 and 38.
That is fewer identical games than strength34's 35 and 31, because two roll-ups of
heuristic changes sit in this span. **Roll-ups 137 and 138 left the pile-on within
noise.** The weak seat still loses about 1.9× an average seat's life each round,
and it still takes three dogpiles.

## Games tally

Every run wrote its own lines under [`games-tally/`](games-tally/): 576
strength games, 384 heads-up arena games and 192 pressure games (96 on each
build). That is 1,152 games in all. The RU136 pressure lines carry the revision
`be41a4663970`, because that checkout was detached.

## Method

- `scripts/pin-heuristic.sh be41a4663` ran in the checkout of `8a659e1f4`. It compiled unchanged and was not committed.
- The #9584 patch to `old_stickfingers.go` (above) was local in both checkouts and was not committed. Develop gets the real fix from `feat/bot-r11-look16-1`.
- Decks came from the `work/s82-cards` dump, with its 35 `reversible_card` printings flattened to their front face. All six tables loaded on both builds.
- The box has 4 cores and 15 GB. Strength ran first, four processes at once. Then heads-up and pressure ran four at a time, and the suite ran last.

## Reading with strength16–34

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
- **strength35 (137–138 and the PRs around them, against 136): +12 (−16 to +40), heads-up +4 (−31 to +38)**
