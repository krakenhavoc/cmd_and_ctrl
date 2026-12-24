# Judged positions, judged46 (#3615, S75)

judged44's method on develop `e08b568af` (roll-up 51), with precon decks
only. 80 all-heuristic four-seat games on 8 new lineups of four precons,
each from a different Commander set. The lineups were drawn with Python's
`random.Random(7545000)` and weighted toward the decks judged44's lineups
played least. Its two unplayed decks, blc-squirreled-away and
mkc-blame-game, are in. None of the lineups is one of judged44's or the
six `--tables precon` lineups. Table *t* (1–8) played 10 games at seeds
7545000 + 100·*t* + *g*, *g* = 0–9 (`--rotate --lockstep --block-grace 0
--decision-log --decision-log-mode all`, turn budget 60). Decks come from
the `work/s82-cards` dump, with its 35 `reversible_card` printings
flattened to their front face and its art-series rows dropped. 0 stalls,
0 draws.

| table | decks |
|---|---|
| T1 | mkc-blame-game, blc-squirreled-away, m3c-tricky-terrain, otc-most-wanted |
| T2 | mkc-deep-clue-sea, lcc-veloci-ramp-tor, dsc-endless-punishment, m3c-creative-energy |
| T3 | mkc-blame-game, m3c-graveyard-overdrive, lcc-explorers-of-the-deep, blc-animated-army |
| T4 | mkc-deadly-disguise, m3c-eldrazi-incursion, otc-quick-draw, dsc-endless-punishment |
| T5 | lcc-ahoy-mateys, m3c-eldrazi-incursion, blc-peace-offering, mkc-revenant-recon |
| T6 | otc-quick-draw, dsc-death-toll, m3c-eldrazi-incursion, mkc-revenant-recon |
| T7 | blc-squirreled-away, lcc-veloci-ramp-tor, m3c-tricky-terrain, mkc-revenant-recon |
| T8 | dsc-jump-scare, mkc-revenant-recon, lcc-veloci-ramp-tor, m3c-tricky-terrain |

**The sample.** A window qualifies when it has two or more distinct non-mana
moves. Weights are ×4 for a seat that lost, ×3 for rounds 4–10 and ×1.5
for three or more non-mana moves, with at most one window per game and
kind. Each table has a quota of 4 target, 3 activate, 3 cast, 2 block,
2 attack, 1 pass/hold, 1 choice and, on odd tables, 1 land drop, drawn
with `random.Random(7545022 + t)`. Mulligans and trigger orders are left
out. That is 132 windows.

**The judging.** Eight blind passes judged the sheets, one table each. A
sheet holds the board, the seat's hand, graveyards, commander damage,
the last 30 log lines, the moves without mana taps, and the oracle text
of every card in view. Each clear miss was reviewed against the log of
the rest of the turn. Four were kept. One was the judge's error: Pile On
at Cordial Vampire, which the bot cast at the same turn's end step. That
window is counted as arguable below. `suite run` reproduced the in-game
pick on all 62 clear windows.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees |
|---|---:|---|---:|---:|
| cast | 24 (12, 0) | 9 of 12 (75%, 47–91) | 3 | 6 |
| activate | 24 (13, 0) | 11 of 11 (100%, 74–100) | 0 | 10 |
| target | 32 (18, 0) | 14 of 14 (100%, 78–100) | 0 | 7 |
| block | 16 (4, 5) | 6 of 7 (86%, 49–97) | 1 | 6 |
| attack | 16 (10, 0) | 6 of 6 (100%, 61–100) | 0 | 6 |
| pass / hold | 8 (3, 0) | 5 of 5 (100%, 57–100) | 0 | 4 |
| choice | 8 (2, 3) | 3 of 3 (100%, 44–100) | 0 | 2 |
| land | 4 (0, 1) | 3 of 3 (100%, 44–100) | 0 | 3 |
| **all** | **132 (62, 9)** | **57 of 61 (93%, 84–97)** | **4 (3.0%, 1–8)** | **44** |

The miss rate over all 132 windows is 3.0% (1–8), below judged44's 8.1%
(5–13). Over the clear windows it is 4 of 61, 6.6% (3–16). Three of the
four misses are casts, and two of those are mana-sequencing errors. The
pin misses 17 of the 61 clear windows, all four misses among them, so
today's lead is 13 windows.

| window | kind | seed, table, round (deck) | issue |
|---|---|---|---|
| `judged-08c59e3d-157-s0` | cast | 7545605, T6, round 2 (mkc-revenant-recon) | #7483 (fixed below) |
| `judged-1f906a25-1648-s3` | cast | 7545100, T1, round 8 (otc-most-wanted) | #7484 |
| `judged-65bef702-1104-s3` | block | 7545302, T3, round 7 (m3c-graveyard-overdrive) | #7141 |
| `judged-6bf7daaa-589-s1` | cast | 7545808, T8, round 4 (mkc-revenant-recon) | #3615 |

- #7483 is new: Watcher of Hours suspended over Arcane Signet with two lands.
- #7484 is new: Vihaan cast first, which strands the Arcane Signet that
  would have paid for it. The late rock is priced at −0.20, so the turn
  plan's set holding it is worth less than Vihaan alone.
- The block is evidence on #7141: Brawn declined an even trade with a 3/3
  Steelbane Hydra, its graveyard trample unpriced.
- The last window is Hedron Crab, priced at +0.42 and below the bar for
  `LandfallPayoffFirst`, cast after the tapped land drop, so its landfall
  mill was lost.

**In the suite.** judged46 adds 25 `judged` positions, each tagged by kind
with a third tag of `miss`, `pin-miss` or `agree`:

- the 4 misses, with the bot's move as a reject; each unfixed miss has a
  `known-misses.txt` line;
- the 13 clear windows that only the pin misses;
- one agreement per kind.

## A suspend waits for the rock it can't be paid beside (#7483)

Watcher of Hours was suspended for {1}{U} over a castable Arcane
Signet on round 2 (`judged-08c59e3d-157-s0`, #7483): two lands paid for one or
the other, and the suspend's flat +1.00 beat the Signet's +0.80.
`Config.SpecialYieldsToRamp` (`special_yield.go`, described in
[bot.md](../bot.md)) prices a suspend, foretell or plot that costs mana just
below a mana-source cast that clears the bar when the open mana can't pay
for both. In judged46's 80 games that is 2 windows: this one, and a plot of
Lock and Load beside Commander's Sphere.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head, two seats with the switch against two without, both seatings, rotated, lockstep, on T5 and T6 (the Watcher of Hours tables) | 7546000–7546015, 7546100–7546115 | 64 | 32 / 64, 50.0% (38.1–61.9), Elo +0; pairs 0 / 0 / 32 split, an exact mirror |
| `boteval strength --tables precon --seeds 4` against the pin, develop `c3eecf004` | 7547000–7547003 | 48 | 29 / 48, 60.4% (46.3–73.0), Elo +73; pairs 7 / 2 / 15 split |
| the same deals on this branch | 7547000–7547003 | 48 | 28 / 48, 58.3% (44.3–71.2), Elo +58; pairs 7 / 3 / 14 split |

Against the pin, one deal changed winner (the dsc table, seed 7547000,
swapped seating). One more game on the mkc table ended two turns sooner
with the same winner. Every other game is the same game.

The suite has 2499 positions with judged46's. Develop with the positions
passes 2044 and this branch 2045; the pin passes 749. Only
`judged-08c59e3d-157-s0` changes, and it leaves `known-misses.txt`. The
games cannot tell the fix from noise. It is kept because it removes a
clearly wrong decision, with no regression in the head-to-head games or
the suite.

## An opposing commander's team growth in the lethal read (#7546)

`Config.CommanderReadsTeamGrowth` (`team_growth_lethal.go`): the "next
hit is lethal" read of an opposing commander adds the growth its seat's
own activated `team_counters` / `team_pump` rows can pay for on its next
turn. `team_growth_lethal_test.go` rebuilds deal 7605006's Olivia: a 7/7
flier at 10 commander damage beside five Treasures and six lands. Murder
goes at her with the switch on and at a 12/12 trampler with it off.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-noteamgrowth` (otc-most-wanted, lcc-veloci-ramp-tor, dsc-death-toll, mkc-deadly-disguise; mono-red-aggro, boros-voltron, simic-ramp, gruul-counters), both seatings, rotation, lockstep, `GOMAXPROCS=1` | 7606000–7606007, 7606100–7606107 | 32 | 16 / 32, 50.0% (33.6–66.4), Elo +0, pairs 0 / 0 / 16 split, every pair on the same turn |
| `boteval strength --seeds 8` against the pin (curated), develop `cb44bff1a` then the branch, `GOMAXPROCS=4` | 7607000–7607007 | 48 | 20 / 48 on both, 41.7% (28.8–55.7), Elo −58, pairs 2 / 6 / 16, all 48 the same winner on the same turn |
| suite | | 2503 | 2054 on both (pin 752), the same 449 misses |

The games can't tell it from noise: the read fired in none of them. Deal
7605006 also replays move for move, because once Olivia's hit was lethal
the bot had no removal to point at her. The change is kept because it
removes a clearly wrong read with no regression.
