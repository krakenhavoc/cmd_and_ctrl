# Auto-pay plans restricted mana for an activated ability it admits (#7847, S83)

An engine change with no `Config` switch ([ADR 0040, amendment 2026-12-24](../decisions/0040-mana-pipeline.md#amendment-2026-12-24--restricted-mana-is-planned-for-an-activated-ability-it-admits-7847)):
the bot pays activations through the same planner as a player, so it is offered
Walking Ballista's {4} beside two Powerstones and two Islands, and an equip taps
a Powerstone before the Island a held Opt needs.

Both runs are on develop `30cde900da`, then the branch rebased onto it.

| measurement | tables | seeds | games | result |
|---|---|---|---:|---|
| `boteval strength --no-games` | the suite | none | 0 | 2485 / 2752 on both (pin 825); 267 known misses, 0 new, and the same pick on every position |
| `boteval strength --seeds 8` against the pin | curated, the nightly's three | 1000–1007 | 48 each | 32 / 48 on both, 66.7% (52.5–78.3), Elo +120 (+18 to +223), pairs 9 / 1 / 14; 0 stalls; every game the same winner on the same turn |

So these games and positions measure no regression and no gain: none of them
turns on this payment. The case for the change is the owner's decision and the
boards in `legal/restricted_activation_autopay_test.go`.

The sweep there builds 400 random boards, with eight kinds of restricted
source among the lands, and dispatches every offered cast, activation and mana
ability: 4,320 moves, none refused, and none of the three sources that refuse
every activation there was tapped for one. 491 Powerstones and Pit Automatons
were.
