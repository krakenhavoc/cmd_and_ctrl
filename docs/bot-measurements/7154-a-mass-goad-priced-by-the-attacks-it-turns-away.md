# A mass goad priced by the attacks it turns away (#7154, S75)

Disrupt Decorum ("Goad all creatures you don't control") declared no
purpose, so its cast kept the flat proxy. In #3615's `precons5` sweep it
was cast in 0 of 62 windows on the mkc table. Disrupt Decorum, Fast
Forward and Taunt from the Rampart now declare `goads_opponents`, and
`Config.PriceMassGoad` (`mass_goad.go`, [bot.md](../bot.md)) prices the
cast by the attacks it turns away. `heuristic-nomassgoad` turns it off.
All runs: develop `6d270a474` (roll-up 31), decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings
flattened, lockstep, rotation, `--block-grace 0`, turn budget 60.

| run | tables | seeds | games | result |
|---|---|---|---:|---|
| all-heuristic, switch off | mkc (four precons) | 50200–50215 | 16 | Disrupt Decorum offered in 39 windows (4 games), cast in 0 (`never`); Taunt from the Rampart 3 of 15 windows |
| all-heuristic, switch on | mkc | 50200–50215 | 16 | Disrupt Decorum 4 of 10 windows, cast in all 4 games it was offered; Taunt 5 of 7 windows; mkc-blame-game won 8 of 16 both ways |
| head to head against `heuristic-nomassgoad` | mkc | 320000–320031 | 64 | 31 / 64, 48.4% (36.6–60.4), Elo −11; deals won both seatings 1 / 2, 29 split |
| `boteval strength --seeds 4` against the pin, with it | precon (six tables) | 320100–320103 | 48 | 26 / 48, 54.2% (40.3–67.4), Elo +29; pairs 4 / 2, 18 split |
| the same, `--current heuristic-nomassgoad` | precon | 320100–320103 | 48 | 26 / 48, the same; 47 of 48 games the same winner on the same turn (mkc 320103 unswapped: the same winner on turn 17, not 13) |
| strength suite | | | 1,449 positions | 1248 on develop and with it (judged 883 / 1084); the pin 528; no new miss |

The games can't tell it apart: the deck that holds Disrupt Decorum casts
it about once a game at most. The change is kept because it removes a
clearly wrong decision (the deck's goad sweep was never cast) with no
regression in games or the suite. `mass_goad_test.go` pins the cast over
a vanilla creature (it fails with the switch off) and the cases where
the goad adds nothing: an empty board, a wall, a creature the bot has
goaded already, and a lone opponent whose goaded attackers could kill
the bot. `TestMassGoadsDeclareIt` pins the three declarations.
