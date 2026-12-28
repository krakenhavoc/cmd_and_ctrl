# Damage is doubled at the chosen player's creatures (#9175, S75)

`SweepReadsDamageDoublers` and `PickReadsDamageDoublers`, on in `DefaultConfig()`, off
in `BaselineConfig()` and with `heuristic-without:<Switch>`. What they do is in
[../bot/9175-damage-doubled-at-the-chosen-players-creatures.md](../bot/9175-damage-doubled-at-the-chosen-players-creatures.md).

**The window** (run at seed 9200202, m3c table, kept in `heuristic/testdata/`). An
opponent's Sawhorn Nemesis has chosen the bot. With the sweep switch off the bot casts
Kozilek's Return, 2 damage to each creature, for +1.21 and loses its 3/4 commander and
two 3/3s. With it on the bot does not cast it. With no Nemesis choosing the bot it
still casts it.

**Aimed damage** had the same gap. No game window was found for it, so
`PickReadsDamageDoublers` rests on unit tests over the same board.

**Suite and games.** Measured together with #9182, on the same games: 2769 of 2960
with and without, no new miss, and 23 of 46 decided games. The table, seeds, the two
draws and the limits are in
[9182-what-the-stack-already-does.md](9182-what-the-stack-already-does.md).
