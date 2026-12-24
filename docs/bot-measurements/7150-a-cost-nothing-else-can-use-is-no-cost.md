# A cost nothing else can use is no cost (#7150, S75)

Three switches, turned off together by `heuristic-idlecostskept`. The rules
are in [bot.md](../bot.md), under "A cost nothing else can use is no cost". Each
has a unit test that fails with it off and holds the nearest case that must
not change:

| switch | test | what must not change |
|---|---|---|
| `IdleManaNow` | `TestClueIsCrackedWithIdleMana`, `TestMapIsCrackedBeforeCombatWithIdleMana`, `TestFloatingManaCastsAnIdleRock`, `TestIdleManaDoesNotCastADoomedDork` | mana a held instant needs; a mana dork that a static shrink kills as it enters |
| `CopyIdleTriggers` | `TestIdleManaCopiesItsOwnTrigger` | a trigger that costs the bot something |
| `IdleEnergyFree` | `TestIdleEnergyIsSpent` | energy another row spends |

The suite is 2057 of 2502 (pin 750). Eight known misses pass and nothing else
is newly missed: `judged-01f683dd-1704-s1`, `judged-22e86ecc-1700-s0`,
`judged-085b0d3c-1107-s0`, `judged-87b64a34-2335-s1`,
`judged-ebfa960f-1337-s1`, `judged-6a6f3947-1512-s3`,
`judged-736069b1-540-s2` and `judged-bac9e9cc-1405-s0`.

`heuristic` against `heuristic-idlecostskept`, 16 deals × 2 seatings a table:

| table | seeds | games | wins with | wins without | share (95% CI) |
|---|---|---:|---:|---:|---|
| mono-red-aggro, simic-ramp, esper-control, mono-black-aristocrats | 7150000–7150015 | 32 | 16 | 16 | 50.0% (33.6–66.4) |
| mono-blue-artifacts, izzet-spellslinger, orzhov-aristocrats, gruul-counters | 7150100–7150115 | 32 | 16 | 16 | 50.0% (33.6–66.4) |
| mkc-deep-clue-sea, lcc-blood-rites, lcc-explorers-of-the-deep, m3c-eldrazi-incursion | 7150200–7150215 | 32 | 16 | 16 | 50.0% (33.6–66.4) |

These games show little either way. In all 48 deals the same chair won in both
seatings, and only one (7150210) ended on a different turn, so the switches
rarely changed a game. They are kept for the positions, not for a measured
gain in strength.

The dork's guard reads `Purpose.OpponentsCreaturesShrink`, declared on Elesh
Norn, Grand Cenobite, M.O.D.O.K. and Ethereal Absolution and held to the printed
cards by `TestOpponentsCreaturesShrinkMatchesThePrintedCard`
(`internal/cards/coverage`). The frozen views that show Elesh Norn gained the
field, additively.
