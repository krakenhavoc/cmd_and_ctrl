# Casts a hold put off for nothing (#7616)

Eleven judged positions where the bot passed its main phase with a spell it
could pay for. Five switches in `heuristic/main_phase_casts.go`:
`BodyBeforeFlash`, `HoldOnLastingMana`, `RemovalPastCounter`, `FreeCastFirst`
and `DelveIsLeftover`.

| suite | before | after |
|---|---|---|
| strength, all areas | 2161 of 2635 | 2165 of 2635 |
| judged | 1781 of 2255 | 1785 of 2255 |

No new miss. Turning each switch off alone changes the decision in one
position each for the first four, and in none for `DelveIsLeftover`.

| position | cause of the pass | now |
|---|---|---|
| `judged-4e55b92c-272-s1` | flash hold: Cathar Commando kept Thalia's mana | cast (`BodyBeforeFlash`) |
| `judged-12fdc3bf-1498-s1` | flash hold: Hullbreaker Horror's hold emptied five mana from the pool and skipped the land | Island (`HoldOnLastingMana`); with it played, Ojutai is cast and the Horror held |
| `judged-1e5fffe2-894-s3` | removal hold: Siren Stormtamer's mana untaps before the hold pays | cast (`RemovalPastCounter`) |
| `judged-09c63e31-2207-s1` | Memnite's +0.10 is under `PassThreshold`; develop equips Skullclamp here | cast (`FreeCastFirst`) |
| `judged-da4e49c6-1196-s2` | delve read as a cost beyond mana, so +0.85 needed the instant bar | still a miss: an opponent's trigger is on the stack. Cast once it resolves (`DelveIsLeftover`) |
| `judged-81a7b2eb-751-s1` | `HoldUpMana` for Pile On, 4 mana | miss: the enumerator offers no convoke payment, so the bot could not cast it with two mana and two creatures |
| `judged-ad052ef7-1252-s3` | `HoldUpMana` for a shield | miss: the view doesn't offer Flawless Maneuver's free cost until the commander is out |
| `judged-4790f403-1731-s2` | flash hold (#6680) | miss: the Faerie Mastermind row doesn't say it triggers on opponents' draws |
| `judged-9fd6b6f6-1521-s1` | no pass on develop: it casts Stroke of Midnight | miss: Rishkar's Expertise declares no purpose |
| `judged-eef18a84-1481-s2` | price: the sweep is declared as -1/-1 | miss: the count is not in the declaration |
| `judged-fd60a5c5-983-s0` | price: Skullclamp costs more than two cards and a Treasure (-1.50) | miss: the draw has no price for finding a third land |

The suite can't show how often the switches fire in games. Games for the batch
this landed in are in [7615](7615-five-judged-groups-in-games.md).

`BodyBeforeFlash` was dropped before the merge: #7733's `FlashHoldCastsTheRest`
had landed on develop and casts the same creature in `judged-4e55b92c-272-s1`.
