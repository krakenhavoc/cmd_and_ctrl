# A race's leftover attacker kills an undefended planeswalker (#8017, S75)

`Config.RaceSpareKillsWalker` (`race_walker_extra.go`). Once a committed
race or attrition plan has declared its swing, `raceAttack` asks
`sureWalkerKill` (#7611) for an attacker outside the swing that certainly
kills an opponent's planeswalker. Certainly means nothing untapped at the
walker's seat can block it and its power reaches the loyalty left. The
attacker goes only while the reserve is spare (`spareReserve`, #7413): no
crack-back the table shows kills the bot with nothing home. The walker
kill is asked for before the free and forcing extras. Its price still
charges what the attacker is worth at home.

In #3615 judged67 (`judged-ffddfdd9-1496-s2`) a race of four at a seat on
14 kept Marauding Raptor home with the bot on 37. Ugin, the Ineffable was
on 1 loyalty beside it, and Ugin's controller had no creature and no
untapped land. With the switch on, Raptor kills Ugin. `BaselineConfig()`
turns it off, and `heuristic-without:RaceSpareKillsWalker` seats today's
heuristic without it.
