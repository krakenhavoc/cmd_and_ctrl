# A counter priced by what it saves (#6717, S75)

`Config.PriceCounterSaves` is described in
[bot.md](../bot.md#a-counter-priced-by-what-it-saves-6717-s75). Found by
#3615's round 9 lost games: three counterspell windows judged blind.

| window | before | after |
|---|---|---|
| `judged-2ed30552-1404-s1` | Counterspell on Withering Torment (4.95), Swords and Path also at Tatyova | pass; each of the three counters 0.00 |
| `judged-b2729770-692-s0` | pass (Spell Pierce kept, 1.90 below the reserve) | Spell Pierce at Doubling Season, caster on one open mana |
| `judged-0a986a21-1426-s2` | Force of Negation on Thought Vessel (2.10), empty hands | pass; the rock 1.05, kept |

The Spell Pierce window's frozen view gains `counter_unless_pays: 2` on the
Spell Pierce card, the purpose a live view carries now (additive, like the
help-opp re-capture). On develop `92e2f6c21` the suite goes from 665 to 668
of 829 (with the stale #6699 known-miss line for `judged-640ed4c9-1720-s0`,
which develop already passes, deleted); no other position changes. The pin
stays at 414.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-flatcounters`, curated and wide | 1000–1023 | 240 | 120 / 118 (2 draws), 50.4% (44.1–56.7), Elo +3 (−41 to +47) | 1 / 0, 118 split |

Both seats of the head to head ran a build that also carried #6700's and
#6696's changes (on for both sides), and #6696's broader first draft. The
games cannot tell it from noise: counters are rare outside
`azorius-counters` and `esper-control`, and 118 of 120 deals split. It is
kept for the three windows it fixes, with no regression.
