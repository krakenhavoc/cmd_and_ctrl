# Judged positions, judged48 (#3615, S75)

judged46's method on develop `cb44bff1a`, with precon decks only. 48
all-heuristic four-seat games on 6 new lineups of four precons, each from
a different Commander set. The lineups were drawn with Python's
`random.Random(7585000)`, weighted toward the decks judged44 and judged46
played least, and checked against their lineups. Table *t* (1–6) played
8 games at seeds 7585000 + 100·*t* + *g*, *g* = 0–7 (`--rotate --lockstep
--block-grace 0 --decision-log --decision-log-mode all`, turn budget 60,
`GOMAXPROCS=1` per table, #7387). Decks come from the `work/s82-cards`
dump, with its 35 `reversible_card` printings flattened to their front
face and its art-series rows dropped. 0 stalls, 0 draws.

| table | decks |
|---|---|
| T1 | m3c-creative-energy, mkc-deadly-disguise, lcc-explorers-of-the-deep, otc-desert-bloom |
| T2 | lcc-blood-rites, mkc-deadly-disguise, otc-most-wanted, blc-squirreled-away |
| T3 | lcc-veloci-ramp-tor, m3c-eldrazi-incursion, mkc-blame-game, otc-quick-draw |
| T4 | dsc-jump-scare, otc-quick-draw, mkc-blame-game, lcc-explorers-of-the-deep |
| T5 | lcc-explorers-of-the-deep, blc-family-matters, m3c-creative-energy, otc-grand-larceny |
| T6 | m3c-graveyard-overdrive, dsc-miracle-worker, blc-peace-offering, lcc-blood-rites |

**The sample** is judged46's (two or more distinct non-mana moves, no two
sharing a label; ×4 for a seat that lost, ×3 for rounds 4–10, ×1.5 for
three or more non-mana moves; at most one window per game and kind;
mulligans and trigger orders left out), with judged46's quota per table
(`random.Random(7585022 + t)`): 99 windows. Six blind passes judged them,
one table each. A sheet held the board, hand, graveyards, commander
damage, the last 30 log lines, the moves without mana taps, and the
oracle text of every card in view. A second review re-derived the 11
clear misses against the rest of the turn. It kept 2 and moved 9 to
arguable. Four of the nine were the judge's error: Nissa survived the
Ripper's 5, the 11-damage line needed a summoning-sick Olivia to attack,
Mind Stone paid for that turn's Blasphemous Act, and the gang block
killed Hakbal. Five could go either way.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees |
|---|---:|---|---:|---:|
| attack | 12 (6, 0) | 6 of 6 (100%, 61–100) | 0 | 4 |
| block | 12 (4, 4) | 4 of 4 (100%, 51–100) | 0 | 3 |
| target | 24 (12, 3) | 8 of 9 (89%, 56–98) | 1 | 2 |
| cast | 18 (13, 0) | 5 of 5 (100%, 57–100) | 0 | 5 |
| activate | 18 (11, 3) | 3 of 4 (75%, 30–95) | 1 | 3 |
| choice | 6 (1, 1) | 4 of 4 (100%, 51–100) | 0 | 4 |
| pass / hold | 6 (1, 0) | 5 of 5 (100%, 57–100) | 0 | 4 |
| land | 3 (0, 0) | 3 of 3 (100%, 44–100) | 0 | 2 |
| **all** | **99 (48, 11)** | **38 of 40 (95%, 83–99)** | **2 (2.0%, 1–7)** | **27** |

The miss rate over all 99 windows is 2.0% (1–7), against judged46's 3.0%
(1–8). Over the clear windows it is 2 of 40, 5.0% (1–17). The pin misses
13 of the 40, one of the two misses among them.

A scan of every unpriced "unrecognised choice" in the logs found a third
cause that no sampled window held: Aurora Shifter paid {E}{E} with Satya,
its legendary commander, as the only creature to copy (#7532, fixed
below).

| window | kind | seed, table, round (deck) | issue |
|---|---|---|---|
| `judged-87dad49b-751-s0` | activate | 7585101, T1, round 5 (otc-desert-bloom) | #7535 |
| `judged-5b706434-1062-s0` | target | 7585302, T3, round 7 (mkc-blame-game) | #7534 |
| `judged-0b55282f-503-s0` | choice (log scan) | 7585104, T1, round 4 (m3c-creative-energy) | #7532 |
| `judged-3f2b2dea-1025-s1` | choice (log scan) | 7585105, T1, round 5 (m3c-creative-energy) | #7532 |

- #7535 is new: Walking Ballista fires its last counter at a player and
  dies. The bot read Agitator Ant's legacy "goad — the goad ends"
  trigger as removal aimed at the Ballista; smart auto-pass already
  ignores that trigger (#7228). It is open.
- #7534 is new: Nelly Borca's suspect went at Octavia, Living Thesis
  (ward {8}) with every land tapped, and the ward countered it.
  `wardCost` stopped at the view's bare `ward` keyword. It is fixed on
  `feat/bot-r11-judged48-2`.

**In the suite.** judged48 adds 24 `judged` positions, each tagged by
kind with a third tag of `miss`, `pin-miss` or `agree`: the 2 misses and
the 2 Aurora Shifter windows, with the bot's move as a reject; the 12
clear windows only the pin misses; and one agreement per kind. The
Ballista and Octavia windows have `known-misses.txt` lines. The suite is
2528 positions. On develop `cb44bff1a` plus the positions, today's
heuristic passes 2074 of 2527 labelled and the pin 761.

## A copy payment reads what it can copy (#7532)

`Config.CopyPaymentReadsTargets` (`become_copy_payment.go`; off =
`heuristic-copypaysblind`). `TestAuroraShifterDeclinesToCopyItsLegendaryCommander`
fails with the switch off. `TestAuroraShifterStillPaysForABetterCopy`
(judged39's board, with Eldrazi Displacer to copy) is the guard.

| measure | games | result |
|---|---:|---|
| head to head against `heuristic-copypaysblind` on T1 and T5, the two m3c-creative-energy tables, both seatings, rotated, lockstep, `GOMAXPROCS=1`, seeds 7586000–7586015 and 7586100–7586115 | 64 | 31 / 64, 48.4% (36.6–60.4), Elo −11, pairs 0 / 1 / 31 split (one deal won by the old behaviour in both seatings), 0 stalls |
| `boteval strength --tables precon --seeds 4 --seed 7587000 --parallel 2` (`GOMAXPROCS=2`), develop `cb44bff1a` then this branch | 48 | 34 / 48 on both, 70.8% (56.8–81.8), Elo +154, pairs 11 / 1 / 12; all 48 games the same winner on the same turn |
| suite | 2527 | 2076 against develop's 2074 (pin 761): the two Aurora Shifter windows; no other position changes |

The games cannot tell the fix from noise, because the window is rare. The
fix is kept because it removes a clearly wrong decision with no
regression in the games or the suite.

## A ward's cost from its row, and no suspect at a suspected creature (#7534)

`Config.WardCostReadsRow` (`ward_targets.go`; off = `heuristic-wardkeywordonly`)
and `Config.SuspectSkipsSuspected` (off = `heuristic-resuspects`).
`TestABareWardKeywordReadsItsRow` builds the warded creature as a game view
does, with the bare `ward` keyword beside the "Ward {3}" row, and fails with
the first switch off. `TestNellySuspectsNeitherOctaviaNorTheSuspectedApe`
is judged48's `judged-5b706434-1062-s0`. With the ward switch off Nelly
suspects Octavia; with the suspect switch off she suspects the Ape, already
suspected (CR 701.60d). Both switches pass the window, so its
`known-misses.txt` line goes. The suspect switch also passes judged25's
`judged-97344243-1421-s2` (Atraxa, already suspected, #7253), whose line goes
too.

| measure | games | result |
|---|---:|---|
| head to head against `heuristic-wardkeywordonly` on T3 and T4, the two Nelly Borca and Octavia tables, both seatings, rotated, lockstep, `GOMAXPROCS=1`, seeds 7586300–7586315 and 7586400–7586415 | 64 | 32 / 64, 50.0% (38.1–61.9), Elo +0, pairs 0 / 0 / 32 split (an exact mirror), 0 stalls |
| `boteval strength --tables precon --seeds 4 --seed 7587000 --parallel 2` (`GOMAXPROCS=2`), develop `cb44bff1a` then this branch | 48 | 34 / 48 on both, 70.8% (56.8–81.8), Elo +154, pairs 11 / 1 / 12; the same winner in all 48 games, two of them a turn or two sooner |
| suite | 2527 | 2078 against judged48-1's 2076 (pin 761): `judged-5b706434-1062-s0` and `judged-97344243-1421-s2`; no other position changes |

## An effects.SacrificeChoice pick gives up the least (#7551)

`Config.PriceEdictPicks` (`choices.go`'s edict branch, #3664): since the
engine tags every `effects.SacrificeChoice` pick `choose_destination:
"sacrifice"`, Rootcast Apprenticeship's "target opponent sacrifices a
nontoken artifact of their choice" gives up the artifact worth least.
data53 found it on seed 7573501 (table 5, turn 9: Mind Stone, Aetherworks
Marvel and Midnight Crusader Shuttle went in list order, Thought Vessel
stayed); `edict_pick_test.go` rebuilds that board.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-edictpickflat`, both seatings, three precon tables each holding a Rootcast deck (m3c-graveyard-overdrive, blc-animated-army, lcc-blood-rites, otc-desert-bloom; otc-grand-larceny, blc-peace-offering, dsc-miracle-worker, m3c-tricky-terrain; blc-squirreled-away, otc-grand-larceny, lcc-ahoy-mateys, dsc-death-toll) | 7574400 + 100·table + 0…15 | 96 | 51 / 45, 53.1% (43.2–62.8), Elo +22; pairs 4 / 1 / 43 |
| against the pin, develop `cb44bff1a` then the branch, data53's tables 4 and 5 | 7573400–7573407, 7573500–7573507 | 16 + 16 | 12 / 16 on both, every game the same winner on the same turn |
| `boteval strength --seeds 8 --seed 7575000` (curated), develop then the branch | 7575000–7575007 | 48 + 48 | 24 / 48 on both, Elo +0, pairs 6 / 6 / 12, all 48 games the same; suite 2054 / 2503 on both (pin 752) |

The window is rare (5 Rootcast picks in data53's 96 games), so the head to
head is noise; the change removes a clearly wrong pick.

## A hand traded for a draw (#7530)

`Config.PriceHandSwaps` (`hand_swap.go`): "you may exile your hand and draw
N" is answered by the hand's cards against the draw. data54 found it in
all-heuristic arena games on develop `cb44bff1a`: 16 of 16 Wheel of
Potential prompts were a yes, 12 of them on a hand of four to six cards.
`hand_swap_test.go` rebuilds 7585500's turn-3 prompt (six cards for three:
keep) and 7585001's (none or one card: take it);
`s82_gap_b59_wheel_hand_swap_test.go` resolves the real Wheel of Potential
and pins the hint on its prompt and on the wire. Games ran with the
`ta11c-*` cube decks built into the measuring binaries only, `GOMAXPROCS=1`
(#7387).

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-handswapblind`, both seatings, rotated, lockstep, three tables holding `ta11c-03-rg` (Wheel of Potential): `ta11c-00-wu, ta11c-01-ub, ta11c-02-br, ta11c-03-rg`; `m3c-tricky-terrain, mkc-deep-clue-sea, ta11c-03-rg, ta11c-04-wg`; `otc-quick-draw, lcc-explorers-of-the-deep, ta11c-03-rg, ta11c-13-wrg` | 7587000 + 100·table + 0…15 | 96 | 49 / 96, 51.0% (41.2–60.8), Elo +7; pairs 1 / 0 / 47 split |
| the decision itself: all-heuristic arena games on the first two tables, develop then the branch | 7585000–7585003, 7585500–7585503 | 8 | a yes on a hand of four or more cards: 12 of 12 → 1 of 12 (Count on Luck, Malicious Affliction, Fabled Passage, Mind Stone for three); hands of 0 and 1 still take the draw |
| against the pin on data54's deals of the first two tables, develop then the branch | 7580000–7580011, 7580500–7580511 | 48 | 26 / 48 → 32 / 48, 66.7% (52.5–78.3); 38 games the same winner, 8 of the 10 flips to today's bot |
| curated `boteval strength --seeds 8` against the pin, develop then the branch | 1000–1007 | 48 | 25 / 48 on both, 52.1% (38.3–65.5), Elo +14; pairs 5 / 4 / 15; all 48 games the same winner on the same turn |

The strength suite is 2054 / 2503 on develop `cb44bff1a` and on the branch (pin 752),
no position changed.

## A counter the pick already has (#7536)

`Config.BeneficialSkipsHeldCounters` (`held_counter_pick.go`): a beneficial
pick that adds an everything counter, or a keyword counter, ranks a
permanent that already has what it grants below the bot's other ones. data54
found it in all-heuristic arena games on develop `cb44bff1a`: 34 of 52 of
Omo, Queen of Vesuva's land picks and 21 of 54 creature picks went to a
permanent already marked, with an unmarked one on offer.
`held_counter_pick_test.go` rebuilds 7585500's turn-10 pick (an Island with
five counters first, an unmarked Forest second) and a flying counter beside
a creature that already flies. Games ran with the `ta11c-*` cube decks built
into the measuring binaries only, `GOMAXPROCS=1` (#7387).

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-heldcounterblind`, both seatings, rotated, lockstep, three tables holding m3c-tricky-terrain (Omo): `m3c-tricky-terrain, mkc-deep-clue-sea, ta11c-03-rg, ta11c-04-wg`; `m3c-tricky-terrain, otc-quick-draw, ta11c-13-wrg, ta11c-19-urg`; `m3c-tricky-terrain, lcc-veloci-ramp-tor, blc-squirreled-away, ta11c-00-wu` | 7588500–7588515, 7588700–7588715, 7588800–7588815 | 96 | 48 / 96, 50.0% (40.2–59.8), Elo +0; pairs 5 / 5 / 38 split |
| the decision itself: all-heuristic arena games on the first table, develop then the branch | 7586500–7586503 | 4 | Omo picks of a permanent already marked, with an unmarked one on offer: 24 → 0 |
| against the pin on data54's deals of the first table, develop then the branch | 7580500–7580511 | 24 | 13 / 24 on both; 22 games the same winner, one flip each way |
| curated `boteval strength --seeds 8` against the pin, develop then the branch | 1000–1007 | 48 | 25 / 48 on both, 52.1% (38.3–65.5), Elo +14; pairs 5 / 4 / 15; all 48 games the same winner on the same turn |

The strength suite is 2054 / 2503 on develop `cb44bff1a` and on the branch (pin 752),
no position changed.

## A card searched into the graveyard is priced by its graveyard plans (#7566)

`Config.GraveyardPickByUse` (`graveyard_pick.go`; off = `heuristic-entombhand`;
see [bot.md](../bot.md)). All runs lockstep, `--block-grace 0`, `GOMAXPROCS=1`
for the arena (#7387), decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened.

| measurement | seeds | games | result |
|---|---|---:|---|
| judged replay: every search into the graveyard in 32 all-heuristic games (mono-black-aristocrats, the Syr Konrad deck, twice at each table, beside golgari-reanimator ×2, or mono-white-weenie and esper-control), each window decided again with the switch on and off | 756700–756715, 756800–756815 | 32 | 26 windows (10 Entomb, 16 Vile Entomber). 20 pick the same card. In the other 6 the switch-off pick was Swamp, Mind Stone, High Market, Fabled Passage or Undead Butler; the switch-on pick was Phyrexian Delver, Warren Soultrader, Bloodghast or Phyrexian Delver |
| head to head, two seats each, rotated, both seatings of each deal, on the same two tables | 756700–756715, 756800–756815 | 64 | 31 / 64, 48.4% (36.6–60.4), Elo −11; pairs 0 / 1 / 31 split |
| `boteval strength --seeds 4` against the pin, develop `a5a6f1cf6` then the branch (`GOMAXPROCS=2`) | 7567600–7567603 | 24 | 12 / 24 on both, 50.0% (31.4–68.6), Elo +0, pairs 3 / 3 / 6; all 24 games the same |

The suite holds 2092 / 2549 on both (pin 767), the same 457 misses.
`judged-acd6d4dd-1164-s3` (#7147's Entomb) still takes Dread Return. The games
can't tell the switch from noise: Entomb and Vile Entomber resolve in about
one game in two, and the card they find rarely decides the game. It is kept
because it removes a clearly wrong pick (a land or a rock entombed in 6 of the
26 windows) with no regression. `TestEntombTakesTheBestReanimationTargetBesideSyrKonrad`
(the live table's window: a bigger body already in the graveyard, so a
sorcery was taken), `TestEntombTakesTheFlashbackCardWithoutReanimation` (and an
unearth creature over a plain one) and `TestBuriedAliveTakesTheThreeBestTargets`
fail with the switch off.
