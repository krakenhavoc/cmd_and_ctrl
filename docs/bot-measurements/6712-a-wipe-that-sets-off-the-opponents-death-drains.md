# A wipe that sets off the opponents' death drains (#6712, S75)

In #3615's lost-games pass (see [Learning from lost
games](3615-learning-from-lost-games.md)) the bot cast Wrath of
God at 8 life into an opponent's Syr Konrad, the Grim and seven more
creatures, and fell to 1 (A 5018, confirmed blind). The older judged miss
`judged-41e22c68-1382-s2` (Day of Judgment into Konrad at 14) is the same
cause. `Config.PriceSweepDrains` (bot.md [A wipe that sets off the
opponents' death drains](../bot.md#a-wipe-that-sets-off-the-opponents-death-drains-6712-s75))
charges the declared drains. Both Konrad windows now pass
(`judged-94e1dc0d-1987-s0` is new). `judged-3ac0ec11-1221-s1` (Supreme
Verdict into Cruel Celebrant and Vengeful Bloodwitch at 18) stays a known
miss: Bloodwitch declares no drain, so the price counts 7 of the 14 life.
Blind, the judge also called that Verdict necessary. The suite goes from
518 of 566 to 520 of 568, one of them the older miss.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-nosweepdrains`, tables A–E | 1000–1015 | 160 | 79 / 79 (2 draws), 50.0% (42.3–57.7), Elo +0 (−54 to +54) | 0 / 0, 79 split |
| `boteval strength` against the pin, curated, develop `800e46342` | 1000–1023 | 144 | 84 / 60, 58.3% (50.2–66.1), Elo +58 (+1 to +116) | 19 / 7 |
| the same with this change | 1000–1023 | 144 | 84 / 60, identical: no game's winner moved | 19 / 7 |

No deal moved, so the change is noise in games. It is kept for the wipe it
no longer casts into a lethal drain.
