# A creature waits out a wipe on the battlefield (#9894, S75)

In seed 102010107, round 13, mono-black was on 8 life. It cast Butcher of
Malakir (5/4) while esper's Elspeth, Sun's Champion sat at 5 loyalty, and her
−3 destroys every creature with power 4 or greater. A permanent's cast read
two kinds of wipe: the bot's own (`KeepWipeReserve`) and, since #9262, one it
had seen in an opponent's hand (`CastReadsSeenWipe`). It didn't read a wipe
on the battlefield, which every seat sees.

With `Config.CastReadsReadySweep` (`ready_sweep_cast.go`), a permanent's cast
is charged `seenWipeShare` (0.75) of its board value, times the share an
opposing permanent's sweep row would remove of it, when both of these hold:

- the row is ready before the bot's next turn: loyalty for a loyalty
  ability, or mana and an untap for the rest;
- the sweep leaves its controller better off (`sweepSuits`).

The removal floor of #9055 (`ready_sweep_removal.go`) uses the same readiness
test. It differs in one way: the row may also be usable now, since a cast
can't stop a response. So a 2/2 is cast in place of a 5/5 that Elspeth's −3
would take, and a walker at 2 loyalty is no threat.

It is part of the #8362 look-ahead series (look20). `BaselineConfig()` turns
it off, and `heuristic-without:CastReadsReadySweep` seats today's heuristic
without it.
