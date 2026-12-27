# A push spares its big attackers, and a gang block is seen past declared ones (#8500, #8501, S75)

**Change.** Two switches, each off in `BaselineConfig()` and with
`heuristic-without:<Switch>`:

- `PushSparesPower`: chump blocks are fed the smallest attackers, so the bigger ones
  are left for a second kill ([how](../bot/8500-a-push-feeds-its-smallest-attackers-to-the-blockers.md)).
- `AttackGangPastDeclared`: only declared attackers the blockers could block draw them
  away, and a gang that kills the attacker is weighed past them
  ([how](../bot/8501-only-attackers-they-could-block-draw-a-gangs-blockers.md)).

**Games.** `boteval strength`, lockstep, rotation, both seatings, turn budget 60, no
stalls. Wilson 95% intervals. The first two rows are today's heuristic against itself
with one switch off, on the table both issues came from (`mono-blue-artifacts`,
`izzet-spellslinger`, `orzhov-aristocrats`, `gruul-counters`).

| against | seeds | current wins | pairs (current / other / split) |
|---|---|---|---|
| `AttackGangPastDeclared` off | 8501000–8501011 | 14 / 24, 58.3% (38.8–75.5), Elo +58 | 2 / 0 / 10 |
| `PushSparesPower` off | 8500000–8500011 | 12 / 24, 50.0% (31.4–68.6), Elo +0 | 0 / 0 / 12 |
| the pin `7f9090ce8b6f`, six precon tables | 7900000–7900003 | 33 / 48, 68.8% (54.7–80.1), Elo +137 | |

**Strength suite.** 2765 of 2958 before and after, no new miss.

**What the games can't show.** 24 games rule out only a large regression, and neither
switch shows a gain. They are kept because each removes a wrong play, shown by unit
tests on boards cut down from the games that found them.
