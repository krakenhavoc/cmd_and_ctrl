# A destroy sees what its pick keeps (#8222, S75)

`Config.DestroySeesKeptPicks` (`destroy_kept_picks.go`, one subtraction in
`moves.go` after `wastedTargetsValue`; off =
`heuristic-without:DestroySeesKeptPicks`). On in `DefaultConfig`, off in
`BaselineConfig`. `block_saves.go`'s free-save read (`killSaveCap`) is
split so a block and a destroy share it (`freeSaveCost`,
`ownFreeSaveCost`). A block is priced exactly as before.

**What changes.** A cast's plain pick (`plainPick`) at an opposing
creature, of a spell that declares no exile or bounce, kept its whole
price, even when the creature's controller keeps it for free. With the
switch the pick keeps at most three things:

- what the cheapest free save costs that player. That is a `survive` row
  with a `Saves` class on another of its permanents for no mana (Selfless
  Spirit), or the creature's own free row and its cheapest fodder
  (Yahenni, Undying Partisan);
- `IndestructibleShare` of its price for a creature that returns to the
  battlefield by itself (`returnsByItself`: Bloodghast);
- its price less what it comes back as, for one that returns as a
  noncreature (`returnsAsNoncreature`: Enduring Curiosity).

An exile or a bounce takes the creature whatever it has (CR 702.12b
names only destroy and lethal damage). Those keep the whole price.

**The windows** (bot120's audit, 72 four-seat precon games on develop
`4b7e45a1b`, table `dsc-death-toll, mardu-vampires, otc-grand-larceny,
mkc-deadly-disguise`, seeds 12012000–007). Yahenni's controller answered
all four of these destroys with a sacrifice, and that seat won all three
games. Replayed on the branch with the same lockstep seeds:

| seed | develop | branch |
|---|---|---|
| 12012002 R8 | Pongify at Yahenni, attacking (+8.56) | Pongify kept (at R10 the Yahenni pick prices −3.89) |
| 12012002 R10 | Withering Torment at Yahenni (+16.71) | not cast at Yahenni |
| 12012004 R9 | Curtains' Call at Edgar Markov and Yahenni (+35.54) | Curtains' Call at Edgar Markov and a Vampire (Yahenni's pair now +22.10) |
| 12012006 R6 | Infernal Grasp at Yahenni, attacking (+59.51) | Infernal Grasp at the Vampire (Yahenni now +27.83, mostly the combat damage it stops) |

All 8 deals of that table had the same winner, on the same round, on
the branch as on develop.

| run | games | branch wins | share (95% CI) | pairs same / split | suite |
|---|---:|---:|---|---|---|
| head to head vs `heuristic-without:DestroySeesKeptPicks`, two seats each, both seatings, `--rotate --lockstep --block-grace 0`, turn budget 40, `GOMAXPROCS=1`: `mardu-vampires, otc-grand-larceny, dsc-death-toll, mkc-deadly-disguise`, seeds 8222100–115 | 32 | 16 | 50.0% (33.6–66.4%) | 0 / 16 | — |
| the same, `orzhov-aristocrats, mardu-vampires, lcc-blood-rites, otc-most-wanted`, seeds 8222200–215 | 32 | 16 | 50.0% (33.6–66.4%) | 0 / 16 | — |
| both tables | 64 | 32 | 50.0% (38.1–61.9%) | 0 / 32 | — |
| `boteval strength --seeds 4 --parallel 1` vs the pin `7f9090ce8b6f`, develop `4b7e45a1b` | 24 | 15 | 62.5% (42.7–78.8%), Elo +89 | 5 (4/1) / 7 | 2630 / 2848 |
| the same, branch | 24 | 15 | 62.5% (42.7–78.8%), Elo +89 | 5 (4/1) / 7 | 2630 / 2848 |

In the head to head the same chair won both seatings of every deal, so
the deck decided each game and the switch changed no result. Against the
pin (curated tables, the `work/s82-cards` dump with its `reversible_card`
printings flattened), every game had the same winner as on develop. One
game ended a round later (table 1, seed 1003, swapped). The suite score
is the same, with no new miss. The games can't show a gain: the table
with Yahenni was won by Yahenni's seat either way. The change is kept
because it removes a clearly wrong decision (a card spent for nothing,
four times) and changes nothing else measured.

Tests (`aiseat/heuristic`, `destroy_kept_picks_test.go`):
`TestDestroyPassesAYahenniThatSavesItself` and
`TestDestroyPassesACreatureASelflessSpiritKeeps` choose the other pick
with the switch on and the old one with it off. Each of the
self-returning and noncreature-returning picks prices below its
switch-off price. The guards: a Yahenni with nothing to sacrifice is
still the pick, a save that costs `{B}` changes nothing, and an exile at
Yahenni keeps its whole price.
