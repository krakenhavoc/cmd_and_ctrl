# A push feeds its smallest attackers to the blockers (`PushSparesPower`, #8500)

An all-in kill at a seat with chump blockers needs attackers only to soak up those
blocks. Each adds no damage, so they tied, and the first one offered went. In seed
1875 that was Deekah (3/3), beside four 1/1 Fractals, at a seat on 1 life behind three
blockers. Four 1/1s were enough, and Deekah was then missing from the kill on a second
seat, on 8.

With the switch on (`push_fodder.go`) an attacker that falls short of the kill, or just
makes it, is charged `PushOverkill` for each point of its power the kill does not use.
The 1/1s go first, and the bigger attackers are left for the second kill. The charge is
a few hundredths against `LethalBonus`, so it only breaks ties. It needs
`PushLeastPower` (#6773), which charges for damage past the kill.

`heuristic-without:PushSparesPower` backs it out.
