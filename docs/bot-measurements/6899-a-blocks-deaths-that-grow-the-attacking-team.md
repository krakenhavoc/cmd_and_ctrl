# A block's deaths that grow the attacking team (#6899, S75)

Found by #3615's round-11 judged study (`judged-4b0d0181-1971-s2`, seed
24306, round 9): at 42 life the bot blocked a 2/2 Solemn Simulacrum with a
2/2 Soldier. Both die, and the attacking seat's Cordial Vampire ("Whenever
this creature or another creature dies, put a +1/+1 counter on each
Vampire you control") puts a counter on each of its twenty Vampires twice.
The row declared no purpose, so the trade scored as an even one (+0.79).

- Cordial Vampire's row now declares what one death puts: `death_payoff`,
  `death_payoff_any_creature`, `team_counters: 1`, `team_subtype: Vampire`.
  `Purpose.TeamCounters` was allowed on an activated row only (#6665); a
  triggered death payoff row may now declare it too, and the new
  `Purpose.TeamSubtype` narrows it (on the wire, `team_subtype`).
- `Config.BlockDeathGrowth` (`block_growth.go`): every creature a block
  kills (the attacker, when the block turns its death on, and each
  blocker it adds to the losses) fires each opposing team-counter death
  payoff that sees that death, times one plus that seat's
  `death_extra_triggers`. The counters on the seat's surviving matching
  creatures are priced like any +1/+1 counter (Power + Toughness) and
  charged through `giftsValue`, the opposition weights' share of what that
  seat gains. A chump the bot needs is not charged: when it is desperate or
  the next attack is lethal, surviving comes first (`judged-422b22be-2040-s3`,
  Warriors chumping a Vampire table at 53 life against 71 power, still
  passes). `heuristic-noblockgrowth` turns it off.

The eight strength positions whose frozen views show Cordial Vampire on
the battlefield now carry the row's declaration, as a live view does
(additive). Decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, lockstep, rotation, Wilson 95%
intervals, develop `e668d7687` plus this change:

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-noblockgrowth`, the wide tables and the lcc precon table (Cordial Vampire is in mardu-vampires, lcc-blood-rites and lcc-ahoy-mateys) | 1000–1015 | 96 | 46 / 46 of 92 decided, 50.0% (40.0–60.0), Elo +0; 4 draws (stalls on the jund-landfall table, on both sides) | none: 46 split |
| `boteval strength` against the pin, the three mixed tables | 1000–1007 | 48 | 31 / 17, 64.6% (50.4–76.6), Elo +104; develop the same, all 48 games the same winner and turn | 7 / 0, 17 split |
| strength suite | | 1022 positions | 871 (+1: `judged-4b0d0181-1971-s2`; no new miss), the pin 450 | |

An exact mirror head to head: the window did not come up on these deals.
It is kept for the clearly wrong decision it removes.
