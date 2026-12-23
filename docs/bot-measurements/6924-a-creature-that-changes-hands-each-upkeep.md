# A creature that changes hands each upkeep (#6924, S75)

From #3615's round 13 lost games: while the bot held Alexios, Deimos of
Kosmos it read it as its own creature, so it neither removed it nor kept
an answer for it, and the next turn Alexios came back at it as an
opponent's growing trampler (E 13001 sw, E 13026 ns, E 13028 sw).
Alexios now declares `control_passes_each_upkeep`, and
`Config.PricePassingControl` prices a removal pick of it as a pick of the
opponent's it becomes (bot.md [A creature that changes hands each
upkeep](../bot.md#a-creature-that-changes-hands-each-upkeep-6924-s75)).
`passing_control_test.go` pins it: Beast Within goes at the bot's own 8/8
Alexios before it passes on, and with the price off it does not.
`passing-control-a2297c42-2182-s2` is the E 13001 sw window after Oko's
+1, replayed on develop `2c5df9b77` with decision logs and Alexios's view
carrying the new declaration. Beast Within on Alexios is now the pick
(14.39, where it was 4.42 and passed). It passes, and the pin misses it.
Discard (E 13026 ns, Kindred Dominance discarded) and the hold of an
answer (E 13028 sw) are not changed.

Measured on develop `a50bef6da` plus the change, 2026-12-18 UTC, wide
table E (jund-landfall, atraxa-superfriends, group-hug, dimir-ninjas; the
group-hug deck holds Alexios), the same dump and settings as #6918 above:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head, `--baseline heuristic-nopassingcontrol` | 1000–1015 | 32 | 15 / 14, 51.7% (34.4–68.6), Elo +12 (−112 to +136), 3 stalls | none: 14 split, 2 with a draw |

Within noise. The change is kept for the decision it fixes, with no
regression in the games or the suite.

**The discard half.** `Config.SweepPassingControl` charges a sweep's
removal of a held Alexios to the next opponent, so a wipe that kills it is
no longer read as a dead card. `sweep_passing_test.go` pins it on the
E 13026 ns board (a 12/10 Alexios, Kindred Dominance and Withering Torment
at the cleanup discard): the wipe is kept, and with the switch off it is
discarded. `sweep-passing-alexios-s0` is that board as a hand-built
strength position; it passes, and develop misses it. E 13028 sw (Deadly
Rollick held until Alexios moved on) is the removal half above: with
`PricePassingControl` the instant's pick of a held Alexios is priced as
an opponent's threat.

**Adapt (#6665).** `Config.PriceAdapt` (bot.md, beside outlast).
`adapt_test.go`: Incubation Druid adapts after combat with the mana
spare (4.35), and passes once it has a +1/+1 counter.

Measured on develop `e668d7687` plus the change, 2026-12-18 UTC, the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
lockstep, rotation, turn budget 60:

| run | tables | seeds | games | result | deal pairs won both ways |
|---|---|---|---:|---|---|
| head to head, `--baseline heuristic-nosweeppassing` | E (group-hug holds Alexios) | 63000–63011 | 24 | 9 / 7, 56.2% (33.2–76.9), Elo +44, 8 draws at the wall clock | 1 current, 0 other, 11 split |
| head to head, `--baseline heuristic-noadapt` | C and M2 (gruul-counters and otc-desert-bloom hold Incubation Druid) | 62000–62007 | 32 | 16 / 16, 50.0% (33.6–66.4), Elo +0 | none: 16 split |
| against the pin | mixed M1–M8 | 64000–64003 | 64 | 44 / 20, 68.8% (56.6–78.8), Elo +137 (+46 to +228); every game the same winner and turn as develop `e668d7687` | 14 current, 2 pinned, 16 split |
| strength suite | | | 1,023 positions | 871 (+1, the new position; no new miss), the pin 451 | |

Table E's draws are both seatings of four deals that ran out the
10-minute per-game wall on a loaded machine, in both seatings alike: a
table E deal (61003) ran out the wall the same way with all four seats at
develop's settings, and seed 63001 played alone ends at turn 21 in four
minutes. Within noise; kept for the decisions it fixes
with no regression in the games or the suite.
