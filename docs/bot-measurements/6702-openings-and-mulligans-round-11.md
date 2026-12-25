# Openings and mulligans, round 11 (#6702)

Round 11 of #3615, on the keep or mulligan and each seat's own turns
1–4. Develop `98c3df32e`, 252 four-seat games: two `heuristic` seats
against two `heuristic-pinned`, `--rotate --lockstep --block-grace 0`,
turn budget 60, on the three curated tables (84 games each, seeds
15000–15083), decks dealt from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, decision logs in `all` mode,
2026-12-17 UTC. No game stalled. The heuristic won 159 of 504
seat-games, 31.5% (27.6–35.7), the pin 93, 18.5% (15.3–22.1).

**Kept hands.** By the lands in the kept seven that make mana by
themselves, and whether it held a rock or a dork ("+r"):

| kept | heuristic: seat-games, wins (95% CI) | pin: seat-games, wins (95% CI) |
|---|---|---|
| no land | 3, 0 | — |
| 1 land | — | 3, 2 |
| 2 lands | 108, 25.9% (18.6–34.9) | 109, 16.5% (10.7–24.6) |
| 2 lands +r | 74, 28.4% (19.4–39.5) | 76, 9.2% (4.5–17.8) |
| 3 lands | 125, 30.4% (23.0–38.9) | 116, 19.8% (13.6–28.0) |
| 3 lands +r | 69, 37.7% (27.2–49.5) | 71, 22.5% (14.4–33.5) |
| 4 lands | 89 (21 +r), 34.8% | 90 (27 +r), 22.2% |
| 5–6 lands | 36 (7 +r), 41.7% | 39 (7 +r), 17.9% |

The heuristic mulliganed 164 times (0.33 a seat-game), the pin 176.
Its two-land sevens kept on the free mulligan won about as often with
no ramp (22 of 76, 28.9%) as with it (16 of 54, 29.6%). The three
no-land keeps were all at seed 15082 (esper-control, boros-voltron,
orzhov-aristocrats), kept "out of mulligans", and all lost.

**Turns 1–4.** Of the heuristic's 2016 own turns 1–4, none played no
land while one was in hand (the pin: none); 141 had no land to play
(the pin 133). At the last main-phase pass of 146 of them (the pin 47)
an untapped mana source was left with a cast on offer, 88 with two or
more. Most are held instants (`hold for an opponent's turn`, 46; hold-up
for a counter or protection), and "nothing worth doing" with only a
reactive spell, an X spell or a card that needs a target in hand (37).
The heuristic cast its commander by its own turn 2 in 18 seat-games, by
turn 3 in 164 and by turn 4 in 184; 138 had not cast it by turn 4 (the
pin: 15, 150, 87 and 252). Fetch lands were cracked the turn they were
played in 81 of 82 drops. Two land-order causes were filed:
checklands and slowlands read as untapped (#6775: Deserted Beach over
Island with Sol Ring on turn 1, seed 15040) and a shockland played
tapped before a tapland on an idle turn (#6776: Hallowed Fountain then
Bojuka Bog, seeds 15002 and 15004).

## The fix (#6702)

`Config.KeepCountsManaLands` and `Config.MulliganNoLandTo`
([bot.md](../bot/2693-the-mulligan-checks-for-something-to-cast.md)). Two
of round 9's three judged keeps pass (`judged-a8d07aa9-7-s3`, a no-land
seven after two mulligans; `judged-d76071dc-6-s0`, Cabal Coffers and
Myriad Landscape) and no other position changes: the suite is 667 of
829 against develop's 665 (`92e2f6c21`). Develop `98c3df32e` plus the change,
`boteval strength --baseline heuristic-oldkeeps`, 2026-12-17 UTC, no
stalls:

| run | seeds | games | current / other | share (95% CI) | deals won both ways (current / other / split) |
|---|---|---:|---|---|---|
| against `heuristic-oldkeeps` | 1000–1031 | 192 | 96 / 96 | 50.0% (43.0–57.0) | 0 / 0 / 96 |
| against `heuristic-oldkeeps` | 15080–15083 | 24 | 11 / 13 | 45.8% (27.9–64.9) | 0 / 1 / 11 |

No deal in seeds 1000–1031 dealt a seat a hand the change reads
differently, so those games are the same game for game. Seed 15082
deals the no-land hands; the one deal won both ways went to the old
keep, which is a single deal. The change is kept for the clear mistake
it removes.

`judged-eac0a6d6-4-s1` (two lands, no ramp, a seven-drop and Lightning
Greaves on the free mulligan) stays a known miss. `KeepTwoLandsNeedRamp`
ships it (and every two-land seven with no rock, dork or land search its
lands cast) and stays off: against today's heuristic on seeds
1000–1031 (192 games) it won 96 of 192, 50.0% (43.0–57.0), Elo +0,
8 deals both ways each and 80 split, the same null result as the
measurement in "Mana, land drops, mulligans and the commander's first
cast" above. The done-when's narrower hand, two lands and nothing
castable below four, is already shipped on the free mulligan by
`KeepNeedsCast`; that position's hand casts Lightning Greaves and
Ripples of Undeath on turn 2.
