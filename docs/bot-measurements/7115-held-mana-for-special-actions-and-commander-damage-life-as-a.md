# Held mana for special actions and commander damage, life as a cost, threatens, replaced and free value (#7115, #7116, #7117, #7025, #7118, #7112, #7119, #7120, S75)

Six switches, each with a unit test that fails with it off:

| switch | contestant without it | test |
|---|---|---|
| `HoldUpChargesSpecials` (#7115) | `heuristic-freespecials` | `TestForetellKeepsHeldRemovalMana` (54402 B) |
| `HoldCommanderShields` (#7116) | `heuristic-shieldlifeonly` | `TestShieldIsHeldAgainstCommanderDamage`, `TestFlashShieldIsCastAgainstTheLethalHit` (54206 A) |
| `DeclaredRowsPayLife` (#7117) | `heuristic-lifeproxystack` | `TestDeclaredDrawIsNotPaidForUnderALethalBoard` (54508 A) |
| `PriceThreatens` (#7025, #7118) | `heuristic-threatenremoval` | `TestThreatenHastesTheSickCreatureForTheKill`, `TestThreatenSkipsAGodBelowDevotion` (54106 A) |
| `PriceReplacedValue` (#7119) | `heuristic-blindswap` | `TestDiscoverKeepsAnXSpellForALaterCast`, `TestDredgeForLandsLooksAtTheHand`, `TestImprintSwapKeepsTheBetterCard` |
| `PriceFreeActivations` (#7120) | `heuristic-idlefree` | `TestTeamCounterForAFreeTap`, `TestSacrificeTheEndStepReturns` |

The seven judged18 windows these issues count are answered as the judge did
(run from the judged18 branch, which is not on develop yet):
`judged-d7889e01-582-s2` and `judged-ca6e3e44-1515-s3` (#7118),
`judged-93eb2719-710-s0`, `judged-ac21c868-2304-s0` and
`judged-f991b103-1222-s0` (#7119), `judged-0066d9fe-1424-s3` and
`judged-e650f24c-794-s3` (#7120). #7112 changes what six cards
declare, not a switch (`TestStripRowsDoNotMatchAnOpponentsWindows`).

Games: `boteval strength --no-suite --tables precon`, revision `5f820f80d5`,
2026-12-21 UTC, no stalls. Each switch against today's heuristic without it, 2
deals from seed 7100 (24 games):

| contestant without the switch | games won with it | share (95% CI) | deals the switch changed |
|---|---|---|---|
| `heuristic-freespecials` | 12 of 24 | 50.0% (31.4–68.6%) | 1 of 12 |
| `heuristic-shieldlifeonly` | 12 of 24 | 50.0% (31.4–68.6%) | 0 of 12 |
| `heuristic-lifeproxystack` | 12 of 24 | 50.0% (31.4–68.6%) | 0 of 12 |
| `heuristic-threatenremoval` | 12 of 24 | 50.0% (31.4–68.6%) | 0 of 12 |
| `heuristic-blindswap` | 12 of 24 | 50.0% (31.4–68.6%) | 0 of 12 |
| `heuristic-idlefree` | 12 of 24 | 50.0% (31.4–68.6%) | 0 of 12 |

A deal counts as changed when its two seatings differ in winner or last turn.
These tables hardly reach the six rules, so the 50% says nothing about their
strength either way: the evidence for them is the unit tests and the judged
windows above.

Against `heuristic-pinned`, 3 deals from seed 7200 (36 games):

| revision | games won | share (95% CI) |
|---|---|---|
| `5f820f80d5` (this change) | 19 of 36 | 52.8% (37.0–68.0%) |
| `2fa3864fca` (develop before it) | 20 of 36 | 55.6% (39.6–70.5%) |

33 of the 36 games end with the same winner on the same turn in both runs.
