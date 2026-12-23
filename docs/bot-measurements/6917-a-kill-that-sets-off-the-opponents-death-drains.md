# A kill that sets off the opponents' death drains (#6917, S75)

From #3615's round 13 lost games: the bot killed opposing creatures one at
a time without counting what each death set off. Niv-Mizzet, Parun's pings
went into creatures while Falkenrath Noble under Teysa Karlov drained the
bot 2 per death, from 26 to 1 and then dead (C 13011 sw), and a Bolt at a
Frog Lizard went into the drains at 10 life (C 13002 sw).
`Config.PriceKillDrains` (bot.md [A kill that sets off the opponents'
death drains](../bot.md#a-kill-that-sets-off-the-opponents-death-drains-6917-s75))
charges the kill #6712's sweep price for one death. `kill_drains_test.go`
pins it: at 2 life the Bolt into a 2-point drain is refused, and at 30 it
is cast. `kill-drains-cdc6b359-1532-s0` is the C 13011 sw window at 1
life, replayed on develop `2c5df9b77` with decision logs: ping an
opponent, never a creature that dies. It passes, and the pin misses it.
The victim's own value on dying is the next section.

Measured on develop `a50bef6da` plus the change, 2026-12-18 UTC, curated
tables, the same dump and settings as #6918 above:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head, `--baseline heuristic-nokilldrains` | 1000–1015 | 96 | 49 / 47, 51.0% (41.2–60.8), Elo +7 (−62 to +76) | 1 current, 0 other, 47 split |

Within noise, leaning ahead. The change is kept for the decision it fixes
with no regression in the games or the suite.
