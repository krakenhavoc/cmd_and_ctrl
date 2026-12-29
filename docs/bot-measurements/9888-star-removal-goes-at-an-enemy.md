# At a Star table, removal goes at an enemy before an ally (#9888, S75)

`Config.StarAllyRemoval` (`star_removal.go`; off = `heuristic-without:StarAllyRemoval`)
is on in `DefaultConfig` and off in `BaselineConfig`. The field is in
`config_general.go`, after `StarAware`.

**What changes.** At a Star table a removal pick at an ally of convenience's permanent,
and an answer at its spell, is scaled by `StarAllyWeight / StarEnemyWeight` (0.25). A
racing ally and every other table are unchanged.

**Star games.** `boteval arena --star --rotate --lockstep --block-grace 0 --turn-budget
40`, decks simic-ramp, izzet-spellslinger, mono-black-aristocrats, gruul-counters and
esper-control, seeds 2940100–2940119, on develop `fbb733bd6` plus this change. `--rotate`
turns each policy-and-deck pair round the table, so the decks stay with their policy.
The deals were played twice, with the policies swapped on every deck: in seating A the
switch is on for simic-ramp, mono-black-aristocrats and esper-control, and in seating B
for izzet-spellslinger and gruul-counters. Together each policy plays every deck on
every deal.

| seating | switch on: seat-games, wins | switch off: seat-games, wins |
|---|---|---|
| A (on, off, on, off, on) | 54, 18 | 36, 5 |
| B (off, on, off, on, off) | 40, 10 | 60, 14 |
| **both** | 94, 28: 29.8% (21.5–39.7) | 96, 19: 19.8% (13.1–28.9) |

The null is 20% a seat. Two seats of one policy at a table are negatively correlated,
so the intervals are conservative. Of the 47 wins, the switch-on seats took 28: 59.6%
(45.3–72.4).

Where the bot's targeted actions went (the arena's pressure records, `targeted` and
`removed_targeted`, by the acting seat's policy):

| | switch on | switch off |
|---|---|---|
| targeted an ally's permanent or spell | 118 of 404: 29.2% (25.0–33.8) | 138 of 332: 41.6% (36.4–46.9) |
| targeted removals at an ally's permanent | 34 of 95: 35.8% (26.9–45.8) | 43 of 101: 42.6% (33.4–52.3) |

**Against the pin.** `boteval strength --seeds 4`: 14 of 24 (58.3%, 38.8–75.5), the
same 24 games as develop `fbb733bd6`. Free-for-all tables don't reach the switch. The
suite is 2804 of 2993 with 0 new misses, the same as develop.

**Kept** because it moves targeting from allies to enemies, as ADR 0252 §6 asks, and the
Star games lean its way with nothing regressing. The 40 games can't show a significant
gain on their own.
