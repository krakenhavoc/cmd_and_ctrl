# The crack-back reads team growth (#7546, S75)

`Config.CrackBackTeamGrowth` (`crack_back_growth.go`, [bot.md](../bot.md)):
an opponent's attackers in the crack-back are as big as its best activated
`team_counters` / `team_pump` row makes them, as often as the seat can pay
the row's mana and sacrifices. `heuristic-without:CrackBackTeamGrowth`
turns it off. Measured on develop `639a9ca08` plus the change.

Lockstep, rotation, turn budget 60, `GOMAXPROCS=3`, `--block-grace 0`, no
think deadline, both seatings of each deal, decks from the Scryfall dump
with its `reversible_card` printings flattened.

| table | seeds | games | with / without | deal pairs (with / without / split) |
|---|---|---:|---|---|
| otc-most-wanted, lcc-veloci-ramp-tor, dsc-death-toll, mkc-deadly-disguise (Olivia) | 7546000–7546011 | 24 | 12 / 12 | 0 / 0 / 12, every pair on the same turn |
| mono-red-aggro, boros-voltron, simic-ramp, gruul-counters (Purphoros) | 7546100–7546111 | 24 | 12 / 12 | 1 / 1 / 10 |
| **all** | | **48** | **24 / 24, 50.0% (36.4–63.6)** | **1 / 1 / 22** |

Strength suite: 2161 / 2635 with the switch on and off, no new miss and no
new pass. No position's move changes. Four give a different reason, each a
dearer blocker or a bigger crack-back.

The games can't tell it from noise. Three of the 24 deals ended
differently, all facing Purphoros, God of the Forge's {2}{R}. In 7546102, one on
one at 20 life, the seat with the switch kept Grumgully home from an attack
and won; without it the same seat attacked and lost. In 7546100 it sent
Tatyova where the old read sent Icetill Explorer, and in 7546107 an
attrition swing went at another seat. Every deal at Olivia's table
ended the same: in the suite's positions her controller mostly holds fewer
than the two Treasures one activation costs. Kept because it removes a wrong read of the
board with no regression.
`crack_back_growth_test.go` pins a Bear that stays home from a 4/4 its seat
grows to 12/12 (it attacks with the switch off).
