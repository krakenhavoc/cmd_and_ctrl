# Drains, outlets and what comes back (#6699, S75)

The second pass at #6699 ([bot.md](../bot.md#a-graveyard-card-by-what-it-does-when-it-comes-back-6699-s75)):
ten switches, four cards declared (Eternal Witness, Titania, Lhurgoyf,
Mortivore) and `size_counts: "all_graveyards_creature"`. Nine known misses pass
and leave `known-misses.txt`. Each misses again with its switch off
(`TestDrainAndReturnPositions`).

| position | switch | picks now | picked before |
|---|---|---|---|
| `judged-b7662ab8-832-s1` | `OwnSweepDrains` | Damnation | Gray Merchant |
| `judged-b64d60fb-2001-s0` | `HeldSweepFeedsDrains` | Cruel Celebrant | Dusk Legion Sergeant |
| `judged-3654fe08-2089-s0` | `OutletFeedsPayoffs` | Carrion Feeder | Plague Belcher |
| `judged-33345d1b-1516-s2` | `ShrinkTheFodder` | counters on Gray Merchant | on Plague Belcher |
| `judged-366dcf34-2376-s0` | `LeaveForRecursion` | Deadly Dispute | Carrion Feeder |
| `judged-709dc879-1834-s0` | `ReturnBounceLand` | Golgari Rot Farm | Swamp |
| `judged-d4572d75-2038-s3` | `PriceCastTriggerPicks` | Lhurgoyf | Bloodbraid Challenger |
| `judged-a227a22f-655-s1` | `OpposingEntryCounters` | burn at Grumgully | at Selfless Spirit |
| `judged-e895f3fd-1399-s2` | `ManaDenialByHand` | Mind Stone | the leader's ninth land |

`ReturnRemovalToHand` fixes `judged-e713e487-1319-s2` (Pongify over Bane of
Progress) once Eternal Witness's row says it returns to hand. That position
is frozen as judged50 captured it, without the declaration, so it is listed
as a known miss until a refresh; `TestEternalWitnessTakesTheRemoval` adds
the row and pins the pick.

`judged-aa250e96-1445-s1` still misses, for two prices that are not about
returns. Esper Sentinel's row says it draws on each opposing cast, not that
the caster may pay to stop it. Mother of Runes' repeatable protection is a
flat row, not worth more for the Sun Titan it would guard.

The frozen views were refreshed additively, with what a live view sends: the
four cards wherever they appear, and every card in these ten positions. The
suite is 2152 of 2555, from 2143 of 2554, with no position newly missed. The
same nine pass on the later base with 2751 labelled positions, after the
review fixes below.

`drains_and_returns_test.go` pins each switch and its nearest unchanged
case. With `OpposingEntryCounters` on, `free-before-hold-da8ca022-794-s1`
casts Utter End instead of holding it when `FreeBeforeHold` is off, a pick
the position accepts, so that test turns both off.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against today's heuristic without the ten switches (`heuristic-without:LeaveForRecursion+ReturnBounceLand+...`) on two tables (mono-black-aristocrats, golgari-reanimator, orzhov-aristocrats, mono-green-stompy; lcc-ahoy-mateys, lcc-blood-rites, golgari-reanimator, mono-black-aristocrats) | 7669970–7669977 | 32 | 15 / 32, 46.9% (30.9–63.6), Elo -22; pairs 0 / 1 / 15 split |

That is noise: no stalls, and one of the 16 deals won by the same side both
ways round. Both sides read the new declarations, so the run does not measure
those, and 32 games would not show a small loss either. The switches are kept
for the decisions they correct.

The review after the run corrected four prices, and the games were not rerun
with them. `OwnSweepDrains` and `HeldSweepFeedsDrains` count deaths as
`sweep_drains.go` does, `LeaveForRecursion` lets Meren take one card a turn,
`OutletFeedsPayoffs` does not pay a mana outlet twice, and
`ReturnRemovalToHand` skips creatures with hexproof or shroud.
