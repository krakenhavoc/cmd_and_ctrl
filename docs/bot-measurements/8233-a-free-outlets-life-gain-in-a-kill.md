# A free outlet's life gain in a kill (#8233, S75)

`Config.SacrificeGainBlocks` (`sacrifice_gain_blocks.go`, one call each at
the end of `unblockedPower` in `combat.go` and of `lethalCombatWith` in
`lethal_search.go`; off = `heuristic-without:SacrificeGainBlocks`). On in
`DefaultConfig`, off in `BaselineConfig`. It follows #6727's
`LifelinkBlocks`.

**What changes.** Every check that asks whether a swing kills a seat
subtracts the life that seat gains by sacrificing its creatures to a free
sacrifice outlet it controls, through its own life-gain death payoffs and
death-trigger doublers. The death order is the drain count's: fodder
first, then payoffs, then doublers. A seat with no outlet, or with no
payoff that gains life, gains nothing.

**The window** (audit bot123, seed 12300203, table
`standard-goblin-rush, dsc-endless-punishment, mono-green-stompy,
orzhov-aristocrats`, round 7, heuristic1). heuristic2 was on 23 with
Teysa Karlov, Cruel Celebrant and Spawning Pit. Goreclaw, Terastodon,
Hydra Broodmaster and an Elephant went at it "all-in for the kill". The
trim then marked the seat dead with nothing to spare, and Imperiosaur
stayed home ("nothing worth doing"). heuristic2 chumped, sacrificed the
Celebrant to the Pit, gained 2 and lived on 2. Replayed on the branch,
the same window chooses `Attack heuristic2 with Imperiosaur` ("all-in
for the kill (+25.40)").

| run | games | branch wins | share (95% CI) | Elo | pairs same / split | suite |
|---|---:|---:|---|---:|---|---|
| head to head: two `heuristic` vs two `heuristic-without:SacrificeGainBlocks`, `orzhov-aristocrats, mono-green-stompy, mono-black-aristocrats, standard-goblin-rush` (12310000–015) and `lcc-blood-rites, dsc-endless-punishment, boros-voltron, orzhov-aristocrats` (12310100–115), both seatings, `--rotate --lockstep --block-grace 0`, turn budget 40, `GOMAXPROCS=1` | 64 | 32 | 50.0% (38.1–61.9%) | +0 | 0 / 32 | — |
| `boteval strength --seeds 4` vs the pin `7f9090ce8b6f`, develop `4b7e45a1b` (roll-up 90) | 24 | 15 | 62.5% (42.7–78.8%) | +89 | 5 (4/1) / 7 | 2630 / 2848 |
| the same, branch | 24 | 15 | 62.5% (42.7–78.8%) | +89 | 5 (4/1) / 7 | 2630 / 2848 |
| rebased on develop `1440797d8` (after the Config split, #8221): develop | 24 | 15 | 62.5% (42.7–78.8%) | +89 | 5 (4/1) / 7 | 2644 / 2856 |
| the same, branch | 24 | 15 | 62.5% (42.7–78.8%) | +89 | 5 (4/1) / 7 | 2644 / 2856 |

The head to head can't separate the two: 31 of its 32 deals played the
same game with the switch on and off, and every deal was split, because
the same chair won both seatings. Against the pin, every game had the
same winner on both builds, and one of them (table 2, seed 1000,
swapped) ended at turn 11 instead of 14. The suite is identical, with 0
new misses.

**Verdict:** kept. It removes a clearly wrong, game-deciding decision (a
kill read as secure while the defender's free outlet was on the
battlefield), and nothing measured regressed. A defender with a free
outlet and a life-gain payoff is rare outside the aristocrats decks, so
the games can't show a win-rate change.
