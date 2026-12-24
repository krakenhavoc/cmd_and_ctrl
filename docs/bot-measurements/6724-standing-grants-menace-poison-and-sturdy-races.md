# Standing grants, menace and poison in the kill search, and sturdy races (#6724, S75)

Five switches, described in [bot.md](../bot.md): `KillCountsStandingGrants`,
`MenaceNeedsTwo` and `KillLineTracks` in the kill search, `RaceSturdySeat`
and `RaceBeforeUltimate` in the two-turn race. Each position below passes
with every switch on and misses with its own switch off
(`issue6724_kill_lines_test.go`):

| position | the bot did | it now does | switch |
|---|---|---|---|
| `judged-6f25a146-1963-s3` | Resculpt on Jegantha | Echoing Assault: menace past four blockers | `KillCountsStandingGrants` and `MenaceNeedsTwo` |
| `judged-1dffd6a4-1826-s2` | Whisperwood Elemental | Archetype of Imagination: the team flies | `KillCountsStandingGrants` |
| `judged-7cf76a49-2062-s3` (#3615) | pass | attack with Pantlaza | `MenaceNeedsTwo` |
| `judged-3d14927d-942-s1` | Rogue's Passage | Overrun: ten poison | `KillLineTracks` |
| `judged-6574b032-1382-s1` | The Ur-Dragon at a seat on 35 | The Ur-Dragon at the seat on 12 | `RaceSturdySeat` |
| `judged-70a39372-2341-s3` | attack Tezzeret | attack the last opponent | `RaceBeforeUltimate` |

`judged-1dffd6a4-1826-s2` and `judged-3d14927d-942-s1` are judged29's windows,
new to the suite here. Two frozen views carry the new declarations, as a live
view does, and nothing else in them changed: Echoing Assault's grant and the 4/4
Resculpt gives in `judged-6f25a146-1963-s3`, where the bot counted Resculpt as
clearing a blocker, and Archetype of Imagination's grant in
`judged-1dffd6a4-1826-s2`. With the declarations added to a copy of all 410
positions that hold a card declared here, one decision changes:
`judged-0034b76e-240-s3`, another issue's known miss, passes. Its frozen view is
left as it was.

The suite is 2176 of 2637 (pin 787), against 2170 of 2635 without the change. No
other position changes between agree and miss.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:KillCountsStandingGrants+MenaceNeedsTwo+KillLineTracks` on two tables with Echoing Assault, Archetype of Imagination, Resculpt and mono-green-stompy | 7670000–7670003 | 16 | 8 / 16, 50.0% (28.0–72.0); all 8 deals split |
| head to head against `heuristic-without:RaceSturdySeat+RaceBeforeUltimate` on the same tables | 7671000–7671003 | 16 | 8 / 16, 50.0% (28.0–72.0); all 8 deals split |
| `boteval strength --seeds 4` against the pin, before then after | 7672000–7672003 | 24 | 14 / 24 on both, 58.3% (38.8–75.5), Elo +58; all 24 games the same winner on the same turn |

`RaceSturdySeat` also
sends `judged-dc8e04b7-1840-s2` at its accepted seat without
`FirstStrikeHitCounters`, so that switch's test now holds it off.

The race games were played on an earlier build of this change, which read the
standing grants from the static rows' text on both sides. The others are on the
final build.

The games show no difference either way, and 16 are too few to rule a small one
out.
