# Blocks read halving hits, sacrifices and the attackers' amplifiers (#7725, #7727, #7750, S75)

**Change.** Three switches, each off in `BaselineConfig()` and with
`heuristic-without:<Switch>`. How each works is in
[7725](../bot/7725-a-kill-of-a-halving-attacker-and-an-attacker-that-sacrifices.md)
and [7750](../bot/7750-a-block-reads-the-attackers-damage-amplifiers.md).

- `BlockKillsHalvers`: killing Shredder, Shadow Master stops its later halvings; a
  kill is charged the cards its controller's Skullclamp draws.
- `BlockReadsDamageSacrifices`: damage to Dralnu, Lich Lord is priced as the
  permanents its controller sacrifices.
- `BlockIncomingAmps`: attackers deal their amplified damage (a third seat's Gisela
  too), and Bloodletter of Aclazotz halves the life the bot can lose.

**Games.** Today's heuristic against itself with one switch off, on develop
`5088ed5c4f` plus this change: `boteval strength`, lockstep, rotation, both
seatings, turn budget 60, no stalls. Wilson 95% intervals.

| switch off | tables | seeds | current wins | pairs (current / other / split) |
|---|---|---|---|---|
| `BlockIncomingAmps` | two with Gisela's precon (`mkc-deadly-disguise`), one with Bloodletter (`mardu-vampires`) | 7953000–7953007 | 26 / 48, 54.2% (40.3–67.4), Elo +29 | 2 / 0 / 22 |
| `BlockKillsHalvers` | precon | 7953100–7953103 | 24 / 48, 50.0% (36.4–63.6), Elo +0 | 0 / 0 / 24 |

`BlockReadsDamageSacrifices` was not played again: Dralnu is in none of the tables'
decks, so it can't change a game.

**Strength suite.** 2764 of 2958 before, 2765 after, no new miss. The gain is
`judged-b21546e3-2424-s2`: Evolution Sage wears the bot's Skullclamp, so the
defender's Ape trading for it hands the bot two cards, and the Sage attacks Lord
Windgrace as judged. `BlockKillsHalvers` off, it stays home.

**Still known misses.**

- `judged-fbaba31b-1270-s1` (#7725): Shredder wears its controller's Skullclamp. The
  two cards outweigh the halvings the kill stops, less the card traded at 30 life, so
  the bot takes the hit. The label is in question.
- `judged-fe0de35c-1867-s3` (#7727): the frozen view predates Dralnu's declaration.
  With it stamped as the server sends it now, Frenzied Devils join the block
  (`TestDralnuBlock7727WithItsViewStamped`).

**What the games can't show.** Few deals reach these boards, so they rule out a large
regression and little else. The switches are kept because each removes a wrong read,
shown by unit tests on boards cut down from the games that found them.
