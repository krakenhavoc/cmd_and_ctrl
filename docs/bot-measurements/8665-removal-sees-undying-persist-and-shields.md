# Removal sees undying, persist and shields (#8665, #8667, S75)

Two switches, both on in `DefaultConfig` and off in `BaselineConfig`:

- `Config.RemovalSeesDeathReturns` (`death_returns.go`, #8665). A cast's
  destroy pick (`keptPickPrice`, `destroy_kept_picks.go`) and a declared
  damage pick that kills (`damageCardValue`, `target_purpose.go`) keep at
  most `IndestructibleShare` of their price at an opposing creature that
  `returnsAfterDeath` reads: undying with no +1/+1 counter (CR 702.93a),
  persist with no -1/-1 counter (CR 702.79a), or a `returns_source` row
  (Bloodghast). Before, `keptPickPrice` read only the row, and a damage
  kill read nothing, so Murder at Geralf's Messenger was priced at the
  whole body plus the keyword's bonus in `CreatureValue`.
- `Config.RemovalSeesShields` (`kill_shields.go`, #8667). The same share
  at an opposing creature with a shield counter (CR 122.1c), or with a
  regeneration shield up (CR 701.19a) that it can use (not
  `CantBeRegenerated`). The kill takes the shield, not the creature.

An exile or a bounce is neither a death nor a destruction, so it keeps the
whole price. A token, an undying creature that already has its +1/+1
counter and a persist one with its -1/-1 counter stay dead and keep it too.
Off: `heuristic-without:RemovalSeesDeathReturns+RemovalSeesShields`.

| run | games | branch wins | share (95% CI) | pairs same / split | suite |
|---|---:|---:|---|---|---|
| `boteval strength --tables wide --seeds 24 --current heuristic --baseline heuristic-without:RemovalSeesDeathReturns+RemovalSeesShields`, develop `ad95f922e` plus the change (the wide tables hold Bloodghast's `mardu-vampires` and `jund-landfall`) | 96 | 48 | 50.0% (40.2–59.8%), Elo +0 | 0 / 48 | — |
| `boteval strength --seeds 4` vs the pin `7f9090ce8b6f`, develop `ad95f922e` | 24 | 14 | 58.3% (38.8–75.5%), Elo +58 | 6 (4/2) / 6 | 2760 / 2956 |
| the same, branch | 24 | 14 | 58.3% (38.8–75.5%), Elo +58 | 6 (4/2) / 6 | 2760 / 2956 |

The card dump is `work/s82-cards` with its `reversible_card` printings
flattened. In the head to head every deal split, so the deck decided each
game and the switches changed no result. Against the pin every game had the
same winner on the same turn as on develop, and the suite score is the same,
with no new miss (targeting 111 of 111 both). The games cannot show a gain:
none of the curated decks plays an undying or persist creature, and only
Gleeful Arsonist (a precon) and Bloodghast (wide) come back by themselves.
The change is kept because it removes a clearly wrong decision, a removal
spent on a creature that returns or keeps itself, and changes nothing else
measured.

Tests (`aiseat/heuristic`, `death_returns_test.go`, `kill_shields_test.go`):
a destroy passes an undying 4/4, a persist 4/4, a 4/4 with a shield counter
and one with a regeneration shield for a 3/3 Ogre, and a Bolt passes an
undying 3/3 and a shield-countered 3/3; with the switch off each takes the
old pick or prices higher. The guards: an undying creature with its counter,
a persist one with its counter, an undying token, a creature that can't be
regenerated and an exile at either keep the whole price.

Left for later: a trigger's or a row's destroy (Ravenous Chupacabra,
#8669) still reads only indestructible, and combat's `damageKills` still
reads a shielded creature as dying (#8670).
