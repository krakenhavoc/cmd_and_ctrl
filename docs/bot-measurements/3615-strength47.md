# #3615 strength47: roll-ups 167–170 against roll-up 166

This is a measurement only, with no code changes. Develop at `6a22a272c` (roll-up 170, #10164)
is measured against the heuristic pinned at roll-up 166 (`02bf55c8a`, #10141).
The span is roll-ups 167 (#10144), 168 (#10148), 169 (#10159) and 170.
Together they change 105 files under `server/internal/aiseat` (+4,398 / −35).
Run on 2026-12-29 UTC, 20:47–23:00. Roll-ups 171 (#10168) and 172 merged
during the run and aren't in the span.

**Result: no strength regression, but one engine regression.** Four-seat games are 292 / 282,
+6 Elo (−22 to +34). Heads-up is 191 / 193, −2 Elo (−37 to +33). The suite is
+9 with 0 new misses. There were no stalls or crashes in 960 games. There were **two
draws**, both on one deal (OTC 790890, one in each seating). That deal is a false CR 104.4b
loop draw from roll-up 170's new loop detector. It is bisected below and filed as **#10182**.

## Four-seat (multiplayer): six precon tables, 576 games

These are strength39–46's deals, 790880–790927, each one played in both
seatings, with `boteval strength --tables precon --no-suite --parallel 1
--seeds 12` at `--seed` 790880, 790892, 790904 and 790916, four processes at
once. Every process had `GOMAXPROCS=1` and `GOMEMLIMIT=3000MiB`, and all four
ran to the end. There were 0 stalls and 2 draws, both on one deal. The mean
winning turn was 12.3. The shares are over the 574 decided games.

| deals | RU170 / RU166 | share (Wilson 95%) | Elo (95%) | pairs (RU170 both / RU166 both / split) |
|---|---|---|---|---|
| 790880–790891 | 72 / 70 | 50.7% (42.6–58.8) | +5 (−52 to +62) | 3 / 2 / 66, 1 drawn |
| 790892–790903 | 75 / 69 | 52.1% (44.0–60.1) | +14 (−42 to +71) | 7 / 4 / 61 |
| 790904–790915 | 70 / 74 | 48.6% (40.6–56.7) | −10 (−66 to +47) | 2 / 4 / 66 |
| 790916–790927 | 75 / 69 | 52.1% (44.0–60.1) | +14 (−42 to +71) | 5 / 2 / 65 |
| **all** | **292 / 282** | **50.9% (46.8–54.9)** | **+6 (−22 to +34)** | 17 / 12 / 258, 1 drawn |

By table, 96 games each. No table is significant.

| table | RU170 / RU166 | share (Wilson 95%) | Elo (95%) | one-sided (RU170 / RU166) |
|---|---|---|---|---|
| BLC | 47 / 49 | 49.0% (39.2–58.8) | −7 (−76 to +62) | 2 / 3 |
| LCC | 52 / 44 | 54.2% (44.2–63.8) | +29 (−40 to +98) | 7 / 3 |
| MKC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) | 2 / 2 |
| OTC | 49 / 45 (2 draws) | 52.1% (42.1–61.9) | +15 (−55 to +85) | 5 / 3 |
| DSC | 49 / 47 | 51.0% (41.2–60.8) | +7 (−62 to +76) | 1 / 0 |
| M3C | 47 / 49 | 49.0% (39.2–58.8) | −7 (−76 to +62) | 0 / 1 |

The 29 deals that went to one build in both seatings:
- RU170 (17): LCC 790880, 790889, 790890, 790894, 790903, 790908, 790925; OTC 790900, 790901, 790903, 790919, 790925; BLC 790902, 790917; MKC 790911, 790921; DSC 790902.
- RU166 (12): BLC 790888, 790903, 790908; LCC 790895, 790915, 790922; OTC 790894, 790904, 790910; MKC 790900, 790925; M3C 790889.

They split 17 to 12, against strength46's 3 to 5. That's more one-sided deals
than last round, but still inside the 16 strength45 saw over a span of the same
length. LCC is the highest table at 52 / 44, and that is inside noise. OTC 790903,
which went one way in strength45 (to RU158) and strength46 (to RU162), now goes
to RU170 both ways. It is a deal that flips with small changes.

## The drawn deal: OTC 790890 (engine, roll-up 170, #10182)

OTC 790890 was a draw at turn 12 in both seatings. Both seats run develop's
engine, so the draw doesn't depend on which build sits where. I replayed it on
its own, with the strength run's seating for that game (rotation 10):

```
boteval arena --seats heuristic,heuristic-pinned,heuristic,heuristic-pinned \
  --decks otc-grand-larceny,otc-quick-draw,otc-most-wanted,otc-desert-bloom \
  --games 1 --lockstep --turn-budget 60 --block-grace 0 --max-think 10m --wall 10m --seed 790890
```

As a check, I also ran `boteval arena --rotate --seed 790880 --games 11` on the same seats. It reproduced all 11 of the strength run's unswapped OTC results for 790880–790890 one for one, the draw included.

- **`6a22a272c` (roll-up 170):** the game is a draw at turn 12, `cause: mandatory_loop`. The log says "Moraug, Fury of Akoum's loop repeats with no way to stop (CR 732.4)".
- **`24031a929` (roll-up 169), same pin, same command:** `heuristic-pinned won at turn 14`. This is seat 3 (`otc-desert-bloom`), Moraug's controller.

Here is what happened in round 12. Four lands entered in seat 3's precombat main phase:
Cactus Preserve, then Vengeful Regrowth's Plains, Forest and Mountain. That
gave four Moraug extra combat phases. The seat then had three combats in a
row that went begin combat, Moraug's untap trigger, no attackers, end combat.
At the third, roll-up 170's cycle detector (loop1-2, #10139, ADR 0253)
announced a mandatory loop, and at the fourth it ended the game as a draw.
That is wrong. The extra combats are finite, and declaring no attackers is a choice (CR 508.1a).
Declaring no attackers emits no `EventAttack`, so the detector records no decision beat,
and its "moves toward an end" test doesn't read the queue of extra phases.
#10182 has the log, the done-when and the two candidate fixes. It's loop1's
lane (owner priority), so this round changes no engine code.

## Heads-up: 384 games

This is strength23–46's setup, with the same deals:
- `boteval arena --seats heuristic,heuristic-pinned`, then the same with the seats swapped.
- Six two-deck lineups: `blc-animated-army`/`blc-family-matters`, `lcc-blood-rites`/`lcc-explorers-of-the-deep`, `mkc-blame-game`/`mkc-deep-clue-sea`, `otc-most-wanted`/`otc-desert-bloom`, `dsc-endless-punishment`/`dsc-miracle-worker` and `m3c-tricky-terrain`/`m3c-graveyard-overdrive`.
- Deals 788000 + 100·lineup + 0–31, `--games 32 --lockstep --starting-life 40 --turn-budget 60 --block-grace 0`, `GOMAXPROCS=1`, four at a time, run before the four-seat games.

Every game was decided. The mean winning turn was 10.1.

| lineup | RU170 / RU166 | share (Wilson 95%) | Elo (95%) | pairs (RU170 both / RU166 both / split) |
|---|---|---|---|---|
| BLC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| LCC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| MKC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| OTC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| DSC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| M3C | 31 / 33 | 48.4% (36.6–60.4) | −11 (−95 to +73) | 0 / 1 / 31 |
| **all** | **191 / 193** | **49.7% (44.8–54.7)** | **−2 (−37 to +33)** | 0 / 1 / 191 |

One heads-up deal went to RU166 in both seatings and none to RU170: M3C 788530
(turns 9 and 20). strength46's three one-sided heads-up deals (BLC 788009, MKC
788218 and 788224) all split this round.

## The suite

`boteval strength --no-games` on `6a22a272c` against the RU166 pin gives **2841 / 3028**,
against the pin's 2832. That's +9: choice 88 against 87, and judged 2417 against 2409.
There are **0 new misses**. Combat 100, targeting 118, mana 76 and multiplayer 42 are
equal. 187 misses are known (strength46: 187). The suite grew from 3017 to
3028 positions in the span.

## Not run

The #7943 pile-on pressure set (pile4's lane).

## Games tally

The runs wrote 16 new files under [`games-tally/`](games-tally/): four four-seat
strength runs of 144 games and twelve heads-up arena runs of 32. That is 960 games.
The bisect replays ran with `--no-tally`.

## Tests

Full `go test ./...` passed on develop `6a22a272c`, in a clean worktree of
that commit with no pin (`GOTOOLCHAIN=go1.27.5 go test -p 2 -timeout 60m ./...`),
run after the games: 101 packages ok, 0 test failures. This round adds no
tests, so `-count=20` doesn't apply.

## Method

- `scripts/pin-heuristic.sh 02bf55c8a` ran in a worktree of `6a22a272c`. The pin compiled unchanged and wasn't committed.
- Decks came from the `work/s82-cards` dump, with its 35 `reversible_card` printings flattened to their front face. All six tables loaded (41,729 cards).
- The box has 4 cores and 15 GB. Heads-up ran first, four at a time, then four-seat, four processes at once. The suite started once the first four-seat process finished, and `go test` ran after all the games.
- The bisect build was `24031a929` with the same pin, playing the one game.

## Reading with strength39–46

- strength39 (145–147 against 144): −7, heads-up 0
- strength40 (149 against 148): 0, heads-up 0
- strength41 (150 against 149): −10, heads-up +2
- strength42 (151–152 against 150): +5, heads-up +2
- strength43 (153–154 against 152): +8, heads-up 0
- strength44 (155–156 against 154): 0, heads-up 0
- strength45 (159–162 against 158): +5, heads-up −2
- strength46 (163–166 against 162): −2, heads-up +5
- **strength47 (167–170 against 166): +6 (−22 to +34), heads-up −2 (−37 to +33)**

Roll-ups 171 and later are strength48's span. #10182 is still open on develop
`333636bd1` (roll-up 172), whose loop detector is unchanged since 170.
