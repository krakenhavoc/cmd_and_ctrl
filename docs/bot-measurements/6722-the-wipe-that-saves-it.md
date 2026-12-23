# The wipe that saves it (#6722, S75)

Nine of the 100 games the heuristic lost to the pin in
[Learning from lost games](3615-learning-from-lost-games.md)
turned on a wipe held in hand. Three causes, each with a position:

| window | what happened | cause | now |
|---|---|---|---|
| D 5007 sw seq 2417 (`judged-42119cdf-2417-s2`), D 5014 sw seq 2746 (`judged-f3a8da02-2746-s1`) | Olivia's Wrath held against 31 Plants, and against a board a Vampire swing then kills | the Wrath's X read as the move's X, 0 (#6703, fixed by #6738). The two frozen views still carried the old declaration, so they stayed misses after #6738; they now carry the sweep the wire sends today | pass |
| `judged-f855b256-1803-s3` | Kynaios and Tiro cast, then Blasphemous Act would kill it | the turn plan kept a body that adds mana (Kynaios's end-step land) before its own sweep | pass, `Config.PlanSweepsPaidFirst` |
| E 5022 un seq 2018 (`plan-sweep-f1022c92-2018-s0`, replayed on `800e46342`) | Austere Command ranked first at 22.09, Kynaios cast instead | the two-turn rock comparison put the sweep off a turn (#6710, fixed by #6744 since) | pass on develop; a new position |
| E 5009 un seq 739 (replayed) | Moraug cast over a one-mana Blasphemous Act | not a displaced top pick: the Act prices about 0, because it kills the bot's own 6/6 Alexios at 21 life in round 5. Blind, unclear | left alone |

`Config.PlanSweepsPaidFirst` (on, `plan_sweep.go`) moves a body the
plan's sweep would remove after the sweep even when the body adds mana,
when the mana on hand pays every sweep in the window without it.
`heuristic-rampbeforesweep` seats today's heuristic without it. The suite
goes from 669 of 831 on develop `cc1808b6e` to 673 of 832 (the pin 414),
with no new miss. Wide tables (the decks with wipes), both seatings,
lockstep, rotation, 2026-12-17 UTC, no stalls:

| run | seeds | games | current / other | share (95% CI) | Elo (95% CI) | deals won both seatings (current / other) |
|---|---|---:|---|---|---|---|
| head to head against `heuristic-rampbeforesweep` | 1000–1031 | 128 (2 draws) | 63 / 63 | 50.0% (41.4–58.6) | +0 (−60 to +60) | 1 / 1 |
| develop `98c3df32e` against the pin | 1000–1015 | 64 (2 draws) | 34 / 28 | 54.8% (42.5–66.6) | +34 (−52 to +120) | 7 / 4 |
| this change against the pin | 1000–1015 | 64 (2 draws) | 34 / 28 | identical: no game's winner moved | | 7 / 4 |

A ramp body before a wipe that kills it is a rare window, so the games
cannot see it. It is kept for the decision it fixes.
