# A creature land animated for a fight (#8351, #8352, S75)

`Config.PriceLandAnimation` (`land_animate.go`; one call in `moves.go`
beside `crewAttackValue`; off = `heuristic-without:PriceLandAnimation`).
It's on in `DefaultConfig` and off in `BaselineConfig`. The field is in
`config_bodies.go`, after `AnimateNeedsUntapped`.

**What changes.** A land's own "this land becomes a 2/2 creature until end
of turn" row (`animatesItselfThisTurn`, #7632) is read for its size and
the creature's own keywords off the label, since the card in play sends
no rules text and the row no size. Then:

- **The bot's own precombat main phase and beginning of combat:** the
  row is worth the animated land's best attack (`attackGivenUp`, as a
  crew is, #6663), not the flat ActivateBase. A land that entered this
  turn without haste is worth nothing. When the land is the body the
  team's swing at an opponent is short of a kill (`teamDamage`, the
  lethal search's read), it is worth at least `LethalClockFloor`.
- **An opponent's declare attackers step:** the row is worth
  `shieldLethalSave` when the combat damage coming at the bot through
  its untapped blockers kills it and the land as one more blocker does
  not.

A label without a printed size keeps the old price, and so does a label
that mentions a counter (Raging Ravine: #7632 reads that as a lasting
change). Since #6610, `Config.AnimateLandForKill` (`land_animate_x.go`)
reads two X/X sizes as well: Cactus Preserve's X, the greatest mana value
among the bot's commanders, and Lair of the Hydra's announced X. Under the
same switch an animation that completes a kill is no longer a mana sink
that `SinkManaLast` takes after every cast.

| #6610 run, on develop `7a5b0cf71` | games | branch wins | share (95% CI) | pairs same / split | suite |
|---|---:|---:|---|---|---|
| head to head vs `heuristic-without:AnimateLandForKill`, `boteval strength --tables` on the four OTC precons with Cactus Preserve, and on grand-larceny, quick-draw, blame-game, peace-offering; seeds 21100000–023, turn budget 40 | 96 | 47 | 49.0% (39.2–58.8%) | 1 (0 / 1) / 47 | — |
| `boteval strength --seeds 4` vs the pin `7f9090ce8b6f`, branch; develop identical game for game (24 of 24) | 24 | 14 | 58.3% (38.8–75.5%), Elo +58 | 6 (4 / 2) / 6 | 2756 / 2952, as develop |

**The audit.** 16 all-heuristic four-seat games on develop `06163a87d`,
seeds 14300300–307 and 14300400–407, `--rotate --lockstep
--block-grace 0`, turn budget 40, `GOMAXPROCS=1`, `--oracle-text`, the
flattened `work/s82-cards` dump. The decks are local and not committed:
boros-voltron, gruul-counters, mono-blue-artifacts and
orzhov-aristocrats, each with 4–5 basics swapped for Mutavault, Mishra's
Factory, Inkmoth Nexus and its colours' creature lands, and 7 cards
swapped for Vehicles.

| reading | develop | branch |
|---|---:|---:|
| own-turn animation windows priced at 0 (declined), of 51 whose land then didn't fight | 0 | 34 |
| own-turn animation windows still animated, of 40 whose land then attacked | 40 | 28 |
| of those, priced as completing a kill | — | 1 |
| opponent's-turn animations | 0 | the lethal window below |

The window: seed 14300307, turn 11, seq 1829. At 4 life, five
attackers with 9 power, two ground blockers, Mutavault and an Island
untapped. Develop passes and dies; the branch animates Mutavault
(+20.00), and 3 damage comes through.

| run | games | branch wins | share (95% CI) | pairs same / split | suite |
|---|---:|---:|---|---|---|
| head to head vs `heuristic-without:PriceLandAnimation`, two seats each, both seatings, `boteval strength --tables` on the two audit lineups, seeds 14320000–015, turn budget 40, on develop `be2336346` | 64 | 32 | 50.0% (38.1–61.9%) | 4 (2 / 2) / 28 | — |
| `boteval strength --seeds 4` vs the pin `7f9090ce8b6f`, branch | 24 | 16 | 66.7% (46.7–82.0%), Elo +120 | 6 (5 / 1) / 6 | 2675 / 2878 |
| the same, develop `be2336346`: identical to the branch game for game (24 of 24) | 24 | 16 | 66.7% (46.7–82.0%), Elo +120 | 6 (5 / 1) / 6 | 2675 / 2878 |

The fix removes a clearly wrong decision (a mana sink with no fight
behind it, and a lethal block left unmade) and is noise in games.

**Not done:** a crew to block lethal (the strength suite's
`judged-f4e69f15-1845-s3`, Hedge Shredder) reads the same way but no
audit window showed one; Raging Ravine and the other labels with a
counter in them.
