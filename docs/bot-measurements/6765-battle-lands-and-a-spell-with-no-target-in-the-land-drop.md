# Battle lands and a spell with no target in the land drop (#6765, #6625, S75)

Two facts the land drop lacked. A battle land's "enters tapped unless
you control two or more basic lands" crossed with no entry, so Prairie
Stream went in tapped beside one basic over the Island that cast Arthur,
Marigold Knight (`judged-d5b862da-874-s0`); it now crosses as
`land_entry_basics_at_least` and `Config.BattleLandEntry` counts the
bot's basics. And a hand spell whose target clause has an empty legal
set counted as a play the untapped land buys, so the Swamp went in over
Bojuka Bog for an Infernal Grasp with no creature on the table
(`judged-199558c5-157-s2`); `Config.LandSpellNeedsTarget` leaves it out
of `landUnlocksSpell` and the spend search. Both are off in
`BaselineConfig` and in the arena's `heuristic-nolandfacts`.
`TestBattleLandWithOneBasicIsATapland` and
`TestLandForASpellWithNoTargetIsIdle` pin the windows.

`boteval strength`, two seatings, rotated, lockstep, turn budget 60,
2026-12-18 UTC. The head to head ran on develop `7dc2e4015` plus the
change; the pin runs on develop `d58cbc8a2` with and without it:

| run | seeds | games | current / other | share (95% CI) | Elo (95% CI) | deals won both ways (current / other / split) |
|---|---|---:|---|---|---|---|
| against `heuristic-nolandfacts`, tables A–E | 1000–1015 | 160 | 76 / 83, 1 draw | 47.8% (40.2–55.5) | −15 (−69 to +39) | 2 / 5 / 72, 1 with a draw |
| against `heuristic-nolandfacts`, precon tables | 1000–1007 | 96 | 48 / 48 | 50.0% (40.2–59.8) | +0 (−69 to +69) | 2 / 2 / 44 |
| this change against the pin, curated | 1000–1015 | 96 | 68 / 28 | 70.8% (61.1–79.0) | +154 (+78 to +230) | 23 / 3 / 22 |
| develop against the pin, same deals | 1000–1015 | 96 | 68 / 28 | 70.8% (61.1–79.0) | +154 (+78 to +230) | 23 / 3 / 22 |

The games are noise: few deals reach either window. The change is kept
for the two decisions it fixes, with no regression: the suite passes
824 of 1005 against develop's 823, and no position is lost.
`judged-199558c5-157-s2` passes. `judged-d5b862da-874-s0` stays a known
miss because its frozen view was captured before the battle land's
field existed; the unit test plays the same window from a live view.
