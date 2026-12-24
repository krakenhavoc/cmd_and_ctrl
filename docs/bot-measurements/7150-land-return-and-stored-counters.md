# A graveyard land return's payoffs, and stored counters at the end step (#7150, S75)

Two of #7150's judged windows, free value passed over. Each cause has a
switch that is on in `DefaultConfig` and off in `BaselineConfig`.

- `LandReturnPayoffs` (`land_return.go`): Aftermath Analyst's return of the
  graveyard's lands counts the landfall rows the known lands trigger and the
  death payoffs of the Analyst, charges the Analyst without the rows it has
  used, and goes before the land drop. In `judged-a633f804-1159-s3` the row
  goes from -0.14 to +1.75, over the best cast's +1.50, and is made before
  Tainted Wood.
- `StoredCountersMakeTokens` (`spent_counters.go`): in the bot's own end step
  and the one before its turn, a row that makes a token for its source's own
  counters, which nothing else uses, gets the counters back and needs the main
  phase's bar. In `judged-96b6bf79-2199-s0` Spawning Pit's Spawn goes from
  0.00 to +0.50 and is made.

Measured on develop `bb5e82b693` plus the change, lockstep, rotation, turn
budget 60, Wilson 95% intervals. The head to head is two chairs with both
switches on against two with both off, every deal in both seatings.

| run | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:LandReturnPayoffs+StoredCountersMakeTokens`: orzhov-aristocrats, golgari-reanimator, jund-landfall, dsc-death-toll | 7154000-7154015 | 32 | 16 / 32, 50.0% (33.6-66.4), Elo 0; pairs 0 / 0 / 16 split |
| `boteval strength --seeds 8` against the pin | 1000-1007 | 48 | 25 / 48, 52.1% (38.3-65.5), Elo +14; pairs 6 / 5 / 13 split |
| the same on develop | 1000-1007 | 48 | 25 / 48; all 48 games the same winner on the same turn |

Strength suite: 2392 of 2751 on develop, 2394 on the branch, the pin 821. The
two positions above are the only ones that changed.

Rebased onto develop `59eea48137`, the suite is 2547 of 2774 with no new miss
and both positions pass. The games were not run again there.

The games show no strength difference either way: every deal split and the
interval is about 16 points each side. In 16 logged games of the head-to-head
decks (seeds 7155000-7155015) the bot made at least seven Spawns and returned
its lands at least twice, once for two 5/5s with Omnath, Locus of Rage out.
Both counts are floors, since some games outgrew the decision log's size cap.

Not covered: the Goat in `judged-96b6bf79-2199-s0` is still kept (-0.15). The
sacrifice price counts each death payoff once, without Teysa Karlov's extra
trigger, and gives the outlet's own counter no worth. The bar for giving up a
creature is unchanged, so the bot keeps its blockers. In
`judged-a633f804-1159-s3` the frozen view does not say that Titania's token is
a 5/3 or that Nightmare Shepherd copies the Analyst, so neither is in the
+1.75.
