# Creatures that can't block Questing Beast (#7550)

`Config.ReadBlockerBars` (`blocker_bars.go`) reads the view's
`cant_be_blocked_by`, so a creature with power 2 or less is not counted as a
blocker of Questing Beast. The bot32 window (seed 7600104, round 8) is rebuilt
by hand in `blocker_bars_test.go`: develop has moved on and the same seed no
longer reaches it. The suite's frozen views were captured before the field
existed, so no position can change with it.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-blockbarsblind` on three tables with mono-green-stompy (mono-white-weenie, boros-voltron, wubrg-dragons; orzhov-aristocrats, mono-red-aggro, simic-ramp; selesnya-tokens, esper-control, gruul-counters), both seatings, rotated, lockstep | 7550000–7550007 | 48 | 24 / 48, 50.0% (36.4–63.6), Elo +0; pairs 0 / 0 / 24 split |
| the 1476 windows of one game on the first table, asked with the switch on and off | 7600104 | 1 | 2 differ |

In the first, on turn 3, Questing Beast goes at another opponent: the only
untapped creature there, a 2/1, can't block it. In the second the Beast's next
victim counts that it needs a blocker with more power at home. The games
cannot tell the fix from noise. It is kept because the old price counted
blocks the rules forbid.
