# #8143: an outlet offers the doomed creature's sacrifice on a wide board

`Config.FuelOrderSeesDoom` (`doomed_fuel.go`, one call in `fuel.go`'s
`CostFuelPrice`; off is `heuristic-without:FuelOrderSeesDoom`). The enumerator
offers an outlet's `MaxExpansionPerSource` (12) cheapest payments by
`CostFuelPrice`, and that price was a permanent's whole board value. So on a
token board, the creature an opponent's removal was taking fell past the cap.
The order now charges a permanent of the bot's the share of it the bot keeps, as
`sacrificeCost` does: nothing under an exile, `1 − dyingAnyway` otherwise. What
the payment is priced at doesn't change.

**The window.** Seed 10610001, turn 10, end step, on bot106's audit table
(`dsc-death-toll, m3c-graveyard-overdrive, lcc-blood-rites,
blc-squirreled-away`, `--seed 10610000`). Swords to Plowshares targeted
Bloodroot Apothecary.
- **Develop:** Chittering Witch was offered nine Rats, Pitiless Plunderer, Ogre
  Slumlord and itself, and the bot passed.
- **Branch:** the same 8-game table replays with the same winners. In this game
  the Witch sacrifices the Apothecary in response (−2/−2 on Disa the Restless,
  "dying anyway", +0.30).

All runs use the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, lockstep, rotation, `--block-grace 0` and turn budget 40. Develop is
`49b0a01a8` (roll-up 85) for the head to head and `11d2682b6` (roll-up 86) for
strength. The branch is one commit on roll-up 86.

| measure | result |
|---|---|
| head to head, 2 seats on vs 2 off, both seatings, 16 deals on each of two sacrifice tables (the audit table above, seeds 10611000–015; `mono-black-aristocrats, orzhov-aristocrats, dsc-death-toll, mardu-vampires`, seeds 10631000–015) | on 32 / 64, 50.0% (Wilson 38.1–61.9), 0 stalls. In all 32 deals the same chair won both seatings |
| bot106's 8 audit games on the first table, replayed | the same winner in all 8. One game (10610001) ends a turn later, through the window above |
| `boteval strength --seeds 4` against the pin | 14 / 24, 58.3% (38.8–75.5), Elo +58, pairs 6 (4/2) / 6 split, the same as develop game for game |
| strength suite | 2618 / 2835 (pin 857), the same as develop, no new misses |

The games can't show an effect. The window needs removal at the bot's creature
while one of its outlets has more than 12 candidates, which is rare. The switch
is kept because it removes a clearly wrong pass and nothing regressed.
