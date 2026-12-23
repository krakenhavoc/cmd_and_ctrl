# A kill that needs this turn's marked damage (#6771, S75)

`Config.ReleaseMarkedKills` (bot.md [A kill that needs this turn's marked
damage](../bot.md#a-kill-that-needs-this-turns-marked-damage-6771-s75)) casts
instant damage now when it kills its pick only with the damage marked this
turn. `marked_damage_test.go` pins round 11's C 11031 sw window: Bolt at a
6/6 Sun Titan with 3 damage marked is cast now (held with the switch off),
and an undamaged Titan changes nothing.

Measured on develop `fc6fbe719` plus the change, 2026-12-18 UTC, the
curated tables, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, lockstep, rotation, turn budget 60:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head against `heuristic-holdmarked` | 1000–1023 | 144 | 72 / 72, 50.0% (41.9–58.1), an exact mirror | 0 / 0, 72 split |
| strength suite | | 896 positions | 729, as develop (no new miss) | |

The window is rare, so the games cannot see it. The change is kept for the
decision it fixes.

| head to head against `heuristic-noremovalmana` | 1000–1023 | 144 | 75 / 69, 52.1% (44.0–60.1), Elo +14 (−42 to +71) | 10 current, 7 baseline, 55 split |
| strength suite | | 896 positions | 729, as develop (no new miss); two known misses change their pick | |
