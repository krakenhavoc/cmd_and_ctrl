# A loot after the cast, and Teferi's phase-out (#6788, S75)

`Config.CastBeforeLoot`, `TargetPurpose.PhasesOut` and
`Config.PricePhaseOut` are described in [bot.md](../bot.md) ("A loot after
the cast, and a phase-out is not removal"). Found by #3615's round 11 (lost
games on the wide tables): at wide table E seed 9025 (first seating),
turn 7, Lord Windgrace's +2 discarded the castable Mossborn Hydra
(`judged-25159b46-1192-s1`), and at seed 9014 (second seating), turn 6,
Teferi, Master of Time on 3 loyalty died to its −3 to phase a creature out
for a turn (`judged-dc5224ba-1038-s3`). Both positions pass and leave
known-misses; the suite's frozen views carry the −3's declaration
(additive). `TestLootWaitsForTheCastItWouldDiscard`,
`TestLootWithOtherFodderIsUnchanged` and
`TestPhaseOutThatKillsTheWalkerIsNotUsed` reproduce the old picks.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-walkermisuse`, wide table E | 1000–1031 | 64 | 28 / 32, 46.7% (34.6–59.1), Elo −23 (−110 to +64), 4 draws | 3 / 5, 24 split |
| `boteval strength` against the pin, table E, this change | 1000–1015 | 32 | 18 / 14, 56.2% (39.3–71.8), Elo +44 (−75 to +163) | 4 / 2 |
| the same deals, develop `fc6fbe719` | 1000–1015 | 32 | 20 / 12, 62.5% (45.3–77.1), Elo +89 (−33 to +211) | 5 / 1 |

Table D holds neither walker, and an earlier run there was an exact mirror
(32 of 32 deal pairs split). Table E's games cannot tell the change from
noise: Windgrace is jund-landfall's commander and Teferi one of
atraxa-superfriends' walkers, and the two decisions are a few windows a
game. It is kept for the decisions it fixes. The suite is 733 of 897 on
develop `6558dff72` with the change, the pin 422 (develop 731).
