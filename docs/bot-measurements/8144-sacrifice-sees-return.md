# #8144: a self-returning creature is the cheap sacrifice

`Config.SacrificeSeesReturn` (`sacrifice_self_return.go`, read in
`sacrificeLoss`, `sacrificeCost` and `sacrificePayoffCost`; off is
`heuristic-without:SacrificeSeesReturn`). Some creatures declare a row that
returns them from the graveyard for a price the bot can pay
(`Purpose.SelfReturn`: Bloodghast's landfall return). Sacrificing one now costs
`1 − FuelRecast` (0.45) of its price. That is the share a discard of it is
charged under `DiscardSeesReturn` (#7242). A token doesn't qualify, and neither
does a creature the bot controls but doesn't own.

**The windows.** bot106's audit table (`mono-black-aristocrats,
orzhov-aristocrats, dsc-death-toll, mardu-vampires`, `--seed 10630000`):

| seed | window | develop | branch |
|---|---|---|---|
| 10630002, turn 7 | The Eldest Reborn's edict: Bloodghast, Viscera Seer, Gray Merchant, Syr Konrad | gives up Viscera Seer (−1.75), keeps Bloodghast (−3.09) | gives up Bloodghast (−1.06). The game replays identically up to this window (decks in seat order, `--games 1`) |
| 10630002, turns 4 and 5 | Carrion Feeder may sacrifice Bloodghast before the land drop | −1.39, plays the land | +0.17, still holds for Go for the Throat and plays the land first. Sequencing the sacrifice before the land is not in this change |

All runs use the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, lockstep, rotation, `--block-grace 0` and turn budget 40. Develop is
`49b0a01a8` (roll-up 85) for the head to head and `11d2682b6` (roll-up 86) for
strength. The branch is one commit on roll-up 86.

| measure | result |
|---|---|
| head to head, 2 seats on vs 2 off, both seatings, 16 deals on each of two Bloodghast tables (`mono-black-aristocrats, orzhov-aristocrats, dsc-death-toll, mardu-vampires`, seeds 10632000–015; `mono-black-aristocrats, orzhov-aristocrats, mardu-vampires, golgari-reanimator`, seeds 10642000–015) | on 33 / 64, 51.6% (Wilson 39.6–63.4), 0 stalls. In 31 of 32 deals the same chair won both seatings. The other deal (10642008) went to the switch-on policy in both seatings |
| `boteval strength --seeds 4` against the pin | 14 / 24, 58.3% (38.8–75.5), Elo +58, pairs 6 (4/2) / 6 split, the same as develop game for game |
| strength suite | 2618 / 2835 (pin 857), the same as develop, no new misses |

The games can't separate a small effect, because an edict over Bloodghast or a
sacrifice of it comes up a few times a game at most. The switch is kept because
it removes a clearly wrong pick and nothing regressed.
