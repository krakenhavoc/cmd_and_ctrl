# #3615 strength34: develop after roll-up 136 against roll-up 135

Measurement only: no code changes. Develop at `9ba6824bd` (#9392) is measured
against develop at roll-up 135 (`bafa1305f`, #8938, merged 2026-12-28 00:08Z),
with the heuristic pinned at roll-up 135. The span is roll-up 136 (#9443, merged
02:05Z) and every PR merged straight to develop between and after them, 23
commits in all. Eight touch the bot seat (`aiseat/`): #9380, #9393, #9437,
#9442, roll-up 136, #9433, #9432 and #9392. Strength33's develop build
(`4220ba930`) already had #9380 and #9393. Run on 2026-12-28 UTC, 03:37–05:56.

**Result: no regression.** Four-seat games are 290 / 286, which is +2 Elo
(−26 to +31). Heads-up is exactly even at 192 / 192, 0 Elo (−35 to +35). Both
intervals cover 50%. The suite is +2 with 0 new misses. The pile-on at the seat
with the fewest blockers did not move outside its interval. There were no
stalls. **But three of the four strength processes died with a fatal stack
overflow at the DSC table, and that is #9584.** It is an engine crash and not a
bot fault, and it takes the whole process down, a live server included. #9215
added it inside this span. The numbers below come from reruns with a local
one-file patch, described next.

## The crash (#9584)

The processes at `--seed` 790652, 790664 and 790676 each died at the DSC table,
at games 107, 107 and 103 of 144, with `fatal error: stack overflow`. The loop is
the one #9584 describes: Old Stickfingers (in `dsc-death-toll`) is in a
graveyard, and its 7a CDA (power and toughness are the creature cards in your
graveyard) calls `effects.Cmdr2S30CreatureCardsIn`. Since #9215, that helper
reads each creature card's power with `PowerAnywhereForEffect`, which runs
Stickfingers' own CDA again, with no end. The 790640 process got through its
DSC deals without the trigger. RU135 doesn't have the loop, because #9215 merged
after it. A crashed process writes no report and no tally line, so those three
runs' games were lost.

#9584 was already filed, and its fix is claimed as `feat/bot-r11-look16-1`. That
branch wasn't on the remote when I looked, so I patched one file locally and
didn't commit it: Old Stickfingers' CDA counts the creature cards in its
controller's graveyard and reads no power. That is #9584's fix for this card.
Then I reran the three crashed blocks. The patch is in the engine, so both seats
play under it. It changes no count, only that the CDA no longer recurses. Each
rerun replayed its crashed run move for move up to the crash point (the first
58, 85 and 78 game lines match exactly), then played on. The heads-up and
pressure runs on develop used the patched binary too. The 790640 block is from
the unpatched binary, and it matches.

## Four-seat (multiplayer): six precon tables, 576 games

`boteval strength --tables precon --no-suite --parallel 1 --seeds 12` ran as four
processes at `--seed` 790640, 790652, 790664 and 790676. That gives fresh deals
790640–790687 at every table (strength33 used 790592–790639), each one played in
both seatings. Every process had `GOMAXPROCS=1` and `GOMEMLIMIT=3000MiB`. There
were 0 stalls and 0 draws. The mean winning turn was 12.3 for develop and 12.3
for RU135.

| deals | develop / RU135 | share (Wilson 95%) | Elo (95%) | pairs (develop both / RU135 both / split) |
|---|---|---|---|---|
| 790640–790651 | 70 / 74 | 48.6% (40.6–56.7) | −10 (−66 to +47) | 0 / 2 / 70 |
| 790652–790663 | 72 / 72 | 50.0% (41.9–58.1) | 0 (−56 to +56) | 1 / 1 / 70 |
| 790664–790675 | 74 / 70 | 51.4% (43.3–59.4) | +10 (−47 to +66) | 3 / 1 / 68 |
| 790676–790687 | 74 / 70 | 51.4% (43.3–59.4) | +10 (−47 to +66) | 2 / 0 / 70 |
| **all** | **290 / 286** | **50.3% (46.3–54.4)** | **+2 (−26 to +31)** | 6 / 4 / 278 |

By table, 96 games each. No table is significant.

| table | develop / RU135 | share (Wilson 95%) | Elo (95%) |
|---|---|---|---|
| BLC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) |
| LCC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) |
| MKC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) |
| OTC | 47 / 49 | 49.0% (39.2–58.8) | −7 (−76 to +62) |
| DSC | 49 / 47 | 51.0% (41.2–60.8) | +7 (−62 to +76) |
| M3C | 50 / 46 | 52.1% (42.2–61.8) | +14 (−55 to +84) |

278 of 288 deals split by seat order. Ten went to one build in both seatings:
- Develop (6): DSC 790673, 790674 and 790687 (`dsc-death-toll` won one seating of each); M3C 790668 and 790676 (`m3c-tricky-terrain` won one seating of each); MKC 790657.
- RU135 (4): MKC 790640, OTC 790660, and DSC 790646 and 790667 (`dsc-death-toll` won one seating of each).

That is far fewer than strength33's 63. Strength33 measured against roll-up 133,
and its span held more heuristic PRs. This span's bot changes reach few
four-seat games. Ten one-sided deals, split 6 to 4, give no cause to file.

## Heads-up: 384 games

This is strength23–33's setup with the same deals:
- `boteval arena --seats heuristic,heuristic-pinned`, then the same with the seats swapped.
- Six two-deck lineups: `blc-animated-army`/`blc-family-matters`, `lcc-blood-rites`/`lcc-explorers-of-the-deep`, `mkc-blame-game`/`mkc-deep-clue-sea`, `otc-most-wanted`/`otc-desert-bloom`, `dsc-endless-punishment`/`dsc-miracle-worker` and `m3c-tricky-terrain`/`m3c-graveyard-overdrive`.
- Deals 788000 + 100·lineup + 0–31, lockstep, 40 life, turn budget 60, `--block-grace 0`, `GOMAXPROCS=1`.

Every game was decided. The mean winning turn was 10.0 for both builds.

| lineup | develop / RU135 | share (Wilson 95%) | Elo (95%) | pairs (develop both / RU135 both / split) |
|---|---|---|---|---|
| BLC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| LCC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| MKC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| OTC | 31 / 33 | 48.4% (36.6–60.4) | −11 (−95 to +73) | 0 / 1 / 31 |
| DSC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| M3C | 33 / 31 | 51.6% (39.6–63.4) | +11 (−73 to +95) | 1 / 0 / 31 |
| **all** | **192 / 192** | **50.0% (45.0–55.0)** | **0 (−35 to +35)** | 1 / 1 / 190 |

190 of 192 deals split by seat order. The two one-sided deals are M3C 788514
for develop and OTC 788323 for RU135. Against a pin this close, heads-up is
almost all mirror games.

## The suite

`boteval strength --no-games` on `9ba6824bd` against the RU135 pin: **2776 / 2965**,
against the pin's 2774 (+2), with **0 new misses**. Judged is 2366 against 2365,
and choice is 88 against 87. Combat 97, targeting 111, mana 74 and multiplayer 40
are equal. 189 misses are known, the same as strength33.

## Pile-on pressure (#7943, #8030)

This is focus1's `boteval arena --pressure` setup, unchanged:
- Four seats, lockstep, `--rotate`, `--block-grace 0`, turn budget 40, 40 life, `GOMAXPROCS=1`.
- Three lineups × four deck shifts × four rotated games, which is 48 games a split, on seeds `8030000 + 100·lineup + 10·shift + game`.
- The lineups are focus1's L0–L2 from #8030. Shift `s` seats deck `(k+s) mod 4` of the lineup in contestant `k`'s place. L0 includes `dsc-death-toll`, so the develop runs used the patched binary.
- The watched seat is contestant 0: the heuristic in split A, and `random`, the seat with the fewest blockers, in split B. Under `--rotate` it sits at position `game mod 4`.

Both builds ran here, RU135 from its own checkout. All 192 games ended normally,
with no stalls. The excess uses strength24–33's formula:
- Count each round that starts with all four seats alive.
- A seat's loss is its life at the round's start minus its life at the next round's start, or its final life if there is no next round. The later life is clamped at 0, and so is the loss.
- The excess is the watched seat's loss minus the mean of the other three, with a 95% normal interval over rounds.

Dogpiles (three or more seats attacking, all at one seat, in a four-alive round)
come from `boteval pressure --watch 0`.

| split | build | four-alive rounds | excess on watched, life/round (95%) | life lost watched / other | dogpile rounds (on watched) |
|---|---|---|---|---|---|
| A heuristic | RU135 → develop | 386 → 398 | −0.07 ± 0.48 → −0.06 ± 0.47 | 2.69/2.76 → 2.74/2.80 | 1/140 (0) → 1/146 (0) |
| **B random (fewest blockers)** | RU135 → develop | 367 → 364 | **+1.80 ± 0.66 → +1.93 ± 0.66** | 4.03/2.23 → 4.11/2.18 (1.81× → 1.89×) | **3/102 (3) → 3/102 (3)** |

Between the builds, 35 of the 48 split-B games were identical (same winner, turn
and final life), and 44 had the same winner. In split A the counts were 31 and 43.
**Roll-up 136 and the PRs around it left the pile-on within noise.** The weak
seat still loses about 1.8–1.9× an average seat's life each round, and it still
takes three dogpiles.

## Games tally

Every completed run wrote its own lines under [`games-tally/`](games-tally/): 576
strength games, 384 heads-up arena games and 192 pressure games (96 on each
build). That is 1,152 games in all. The RU135 pressure lines carry the revision
`bafa1305f161`, because that checkout was detached. The three crashed strength
processes wrote no lines. Their games are counted once, from the reruns.

## Method

- `scripts/pin-heuristic.sh bafa1305f` ran in the checkout of `9ba6824bd`. It compiled unchanged and was not committed.
- The #9584 patch to `old_stickfingers.go` (above) was local and was not committed. Develop gets the real fix from `feat/bot-r11-look16-1`.
- Decks came from the `work/s82-cards` dump, with its 35 `reversible_card` printings flattened to their front face. All six tables loaded on both builds.
- The box has 4 cores and 15 GB. Strength ran first, at most four processes at once, including the three reruns. Then heads-up and pressure ran four at a time, and the suite ran last.

## Reading with strength16–33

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
- **strength34 (136 and the PRs around it, against 135): +2 (−26 to +31), heads-up 0 (−35 to +35)**
