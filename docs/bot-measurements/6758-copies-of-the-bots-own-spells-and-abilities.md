# Copies of the bot's own spells and abilities (#6758, #6667, S75)

`TargetPurpose.Copies` and `Config.PriceCopies` are described in
[bot.md](../bot.md) ("A copy of a spell or an ability"). Found by #3615's
round 7 never-cast sweep (Strionic Resonator, 0 of 18 seat-games) and
round 11's precon tables (Stella Lee, 0 of 26). `copy-own-79031328-1037-s3`
is a window from `otc-quick-draw` (seed 30000, seat 3, turn 6): Stella's
copy of the seat's own Epic Experiment, priced −6.4 on develop.
`TestCopyOfItsOwnSpellIsNotACounter` and
`TestCopyOfItsOwnTriggerIsPricedByItsPurpose` (Strionic Resonator copying
Mulldrifter's enters draw) fail with the switch off.

Use counts, all-heuristic arena on the otc table (16 games, seeds
30000–30015, lockstep, rotation), develop `fc6fbe719` against the change:

| card, action | develop: seat-games offered / used (windows, taken) | this change |
|---|---|---|
| Stella Lee, activate (copy) | 6 / 0 (49, 0) | 6 / 6 (10, 10) |
| Reverberate, cast | 3 / 3 | 3 / 3 |

On the lcc table Strionic Resonator's copy stays unused (0 of 3
seat-games): its deck's triggers are Pantlaza's "discover X", which
declares no purpose.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-nocopies`, otc table | 30000–30015 | 32 | 17 / 15, 53.1% (36.4–69.1), Elo +22 (−97 to +140) | 1 / 0, 15 split |
| `boteval strength` against the pin, otc table, this change | 30000–30015 | 32 | 19 / 13, 59.4% (42.3–74.5), Elo +66 | 7 / 4 |
| the same deals, develop `fc6fbe719` | 30000–30015 | 32 | 19 / 13, 59.4% (42.3–74.5), Elo +66 | 6 / 3 |

Noise in games; kept for the decision it fixes. The suite is 732 of 898 on
develop `6558dff72` with the change, the pin 422 (develop 731 of 897).
