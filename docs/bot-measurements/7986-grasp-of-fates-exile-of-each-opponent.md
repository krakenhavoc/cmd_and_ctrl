# Grasp of Fate's exile of each opponent (#7986, S75)

**The miss.** judged65 played 24 precon games on develop `c5efa0d51`. In
two of them (seeds 6565100 and 6565101), Grasp of Fate (`dsc-miracle-worker`)
was offered 36 times and never cast, at +0.90 each time. Its enters
trigger exiles up to one nonland permanent of each opponent, and it
declared nothing, so the cast was priced as an enchantment that does
nothing. In seed 6565100, round 6, Disa the Restless (heuristic1's
commander) and two creatures of heuristic0's were legal picks, and the bot
cast Spirit-Sister's Call (+1.90) instead.

**The change.** Grasp of Fate and Bronzebeak Foragers declare the additive
`Purpose.EntersExilesEachOpponent` (wire `enters_exiles_each_opponent`).
`Config.PriceEnterExileEach` (`enter_exile_each.go`) prices it as a removal
of each live opponent's best nonland permanent, one each. `targetsValue`
prices each pick, as `enter_destroy.go` prices its one pick. Off is
`heuristic-without:PriceEnterExileEach`.

**Measured** on develop `4b2953906` (roll-up 72) plus this branch:

| measure | result |
|---|---|
| head to head, switch on vs off: two seats each, both seatings, rotation, lockstep, turn budget 40, judged65's T1 (`blc-squirreled-away, m3c-graveyard-overdrive, lcc-veloci-ramp-tor, dsc-miracle-worker`), seeds 7986000–015 | 17 / 32, 53.1% (36.4–69.1); pairs 1 same / 15 split; 0 stalls |
| Grasp of Fate cast / offered in those games | on 4 / 5, off 4 / 15 |
| Bronzebeak Foragers cast / offered | on 10 / 14, off 7 / 16 |
| `boteval strength --seeds 4` against the pin | develop and this branch both 16 / 24, 66.7% (46.7–82.0), Elo +120; the same 24 games, winner and turn |
| strength suite | 2511 of 2775, against develop's 2510 of 2774: only the new `judged-7643b5f0-888-s3`, which passes |

`judged-7643b5f0-888-s3` is the seed 6565100 window. Its frozen view's Grasp of
Fate carries `enters_exiles_each_opponent`, as the catalog now declares.
`TestGraspOfFateTakesEachOpponentsPick` holds it to a cast with the switch
and a miss without.
