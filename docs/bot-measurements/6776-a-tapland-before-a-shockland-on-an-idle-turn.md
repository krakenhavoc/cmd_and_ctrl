# A tapland before a shockland on an idle turn (#6776)

`Config.IdleTaplandBeforeShock` ([bot.md](../bot.md#the-land-drop-priced-against-the-turns-mana-6625-s75)).
Found in round 11's opening pass: seeds 15002 and 15004 (esper-control,
turn 1, nothing castable) played Hallowed Fountain tapped and kept
Bojuka Bog, which then entered tapped on turn 2. Develop `98c3df32e`
plus the change, curated tables, two seatings, rotated, lockstep,
2026-12-17 UTC, no stalls:

| run | seeds | games | current / other | share (95% CI) | Elo (95% CI) | deals won both ways (current / other / split) |
|---|---|---:|---|---|---|---|
| against `heuristic-shockfirst` | 1000–1031 | 192 | 96 / 96 | 50.0% (43.0–57.0) | +0 (−49 to +49) | 1 / 1 / 94 |
| this change against the pin | 1000–1023 | 144 | 88 / 56 | 61.1% (53.0–68.7) | +79 (+21 to +136) | 20 / 4 / 48 |
| develop against the pin | 1000–1023 | 144 | 84 / 60 | 58.3% (50.2–66.1) | +58 (+1 to +116) | 18 / 6 / 48 |

Both turn-1 windows are strength-suite positions in the `mana` area
(`tapland-first-338622e1-123-s0`, `tapland-first-c934e2e3-49-s2`,
second tag `tapland-first`), captured by replaying the deals with the
change off. Develop and the pin miss both; with the change the suite
is 693 of 883 against develop `f79df457b`'s 691 of 881, and no other
position changes.
