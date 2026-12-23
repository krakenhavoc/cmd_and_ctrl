# A held Fog the table stops casting (#7252, S75)

`Config.HeldFogReadsCantCast` (`block_fog.go`; off = `heuristic-fogignorescantcast`), rebuilt from judged25's RETURNED `feat/bot-r11-judged25-1`. judged25's `judged-06a555c0-1995-s1` (seed 262502, blc-family-matters, round 11) is in the suite: under the attacker's Dragonlord Dromoka the bot counted a Riot Control stamped `cant_cast` as a Fog and blocked nothing at 26 life facing 33. With the switch Zinnia chumps the Ur-Dragon. `TestAFogTheTableStopsCastingIsNoFog` fails with the switch off. Measured on develop `70ecc233c` (roll-up 47) plus the change, lockstep, rotation, `BlockGrace` off, turn budget 60, decks from the `work/s82-cards` dump with its 35 `reversible_card` printings flattened.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-fogignorescantcast`, wubrg-dragons (Dromoka) with blc-family-matters and blc-peace-offering (Riot Control) at alternate chairs | 725200–725231 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0; every pair split; 0 stalls |
| `boteval strength --tables precon --seeds 4` against the pin, develop then the branch | 743000–743003 | 48 | 24 / 24 both, 50.0% (36.4–63.6), Elo +0, pairs 5 / 5 / 14; all 48 games the same winner on the same turn |
| strength suite | | 2200 positions | 1837 on the branch against develop's 1836 (the new window), the pin 688, no new miss |

The games cannot tell it from noise: the lock and the held Fog rarely meet. It is kept because it removes a clearly wrong decision with no regression in the suite or the games.
