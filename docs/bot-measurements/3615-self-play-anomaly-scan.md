# Self-play anomaly scan (#3615 round 11, S75)

320 all-heuristic four-seat games on develop `98c3df32e`, 40 on each of
the eight tables (curated A–C, wide D–E, precon blc, lcc and mkc; seeds
13000–13039, 13100–13139, … 13700–13739), `--rotate --lockstep
--block-grace 0`, turn budget 60, decision logs in `all` mode, decks from
the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened. A script read every window for what a human would call wrong;
each flagged kind was then read by hand. Rates are per 100 games:

| kind | per 100 games | games | what it was | issue |
|---|---:|---:|---|---|
| main phase 2 ends with a castable non-instant and mana open | 42.8 (+25.0 plan holds, +76.2 deliberate holds) | 71 | mostly wipes kept for a board worth wiping, burn kept for a creature, Dread Return's sacrifice; read as fine | — |
| … of which a mana rock left in hand | 15.9 | 35 | an instant-speed move that waits for the end step vetoed `idleRock` (13 of the first 20) | #6754 |
| the same seat repeats one activation four or more times in a turn | 16.6 | 44 | 5.9 restacked on its own pending item (Scavenging Ooze ×27, Ballista ×4, Zacama ×4); the rest mana sinks and sacrifice outlets doing real work | #6750 |
| lethal on board, the seat survived | 11.6 | 32 | mostly the defender's answer (Teferi's Protection in response, fogs, flash blockers); one attack into a protected seat; one missed double kill | #6762, #6773 |
| an attack where every attacker at a seat died for nothing | 4.1 | 13 | flash blockers (Hullbreaker Horror, Valley Floodcaller, Shimmer Myr); read as fine | — |
| main phase 2 passed with a land drop on offer | 2.5 | 6 | a flash creature or a plan held for the end step took the land drop with it | #6787 |
| an attack at a seat under Teferi's Protection | 2.2 | 4 | `life_total_locked` and `protection from everything` unread | #6762 |
| two open seats a split of the attackers kills, fewer than two died | 0.6 | 2 | the push sent its biggest attacker at the seat that needed least | #6773 |
| a game stalled or at the turn budget | 0 | 0 | none; the longest game ended in round 25 | — |

From the arena's per-card counts, rows offered in many games and never
taken: every ninjutsu (222 offers on `dimir-ninjas`, #6808); Bristling
Hydra's energy, Aftermath Analyst, Hedge Shredder's crew, Strionic
Resonator, Ghostly Pilferer and others (#6809). Two Strionic Resonator
windows are judged positions, `judged-0b77ff66-863-s1` and
`judged-5316555a-1023-s1` (known misses).
