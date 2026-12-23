# Vito's drain in the block's read of a combat (#6791, S75)

`Config.BlockLifeGainDrains` left the attacking seat's "target opponent
loses that much life" rows (Vito, Thorn of the Dusk Rose, Sanguine Bond,
Exquisite Blood) out of the life a combat costs, because their controller
may pick another opponent. `Config.BlockTargetDrains` (`block_drains.go`)
counts them, each lifelinker's whole combat damage per row, when the bot
is that seat's only live opponent, or when that drain on top of the
combat's damage would kill the bot, since its controller then takes the
kill. `block_target_drains_test.go` covers both cases, at 16 life in a
two-player game and at 18 in a four-player one, and each fails with the
switch off. Off in `heuristic-noblocktargetdrains`.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, Wilson 95% intervals, no stalls,
develop `4d39eb5f7` plus this change, 2026-12-21 UTC. The mixed tables are
#3615 round 12's M1–M8 as explicit `--tables` lineups.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-nodeadanyway`, mixed M1–M8 | 85000–85007 | 128 | 64 / 64, 50.0% (41.5–58.5), Elo +0 | 0 / 0, 64 split |
| `boteval strength` against the pin, mixed M1–M8 | 85000–85003 | 64 | 31 / 64, 48.4% (36.6–60.4), Elo −11 | 4 current, 5 pinned, 23 split |
| the same, `heuristic-nodeadanyway` | 85000–85003 | 64 | 30 / 64, 46.9% (35.2–58.9), Elo −22 | 3 current, 5 pinned, 24 split |
| strength suite | | 1038 positions | 917 against develop's 915, no new miss (pin 457) | |

The rule needs a two-player endgame, so it is rare in four-seat games.
Against the pin one game of 64 changed: M5 seed 85001, first seating, went
from a pin win on turn 16 to a bot win on turn 15. The change is kept for
the two judged decisions it fixes, with no regression in games or the
suite.
