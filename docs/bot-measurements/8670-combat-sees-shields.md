# Combat sees shield counters and regeneration shields (#8670, S75)

`Config.CombatSeesShields` (`combat_shields.go`), on in `DefaultConfig` and
off in `BaselineConfig`. The combat kill tests (`kills`, `gangKills`,
`lethalFrom`, `diesFirst`, `firstStrikeKills`) read indestructible,
protection and `CardView.CombatDamageLimit`, but not the two shields
`killShielded` reads (#8667):

- a shield counter (CR 122.1c), which prevents the damage, so deathtouch
  doesn't kill either;
- a regeneration shield that is up (CR 701.19a), unless the creature can't
  be regenerated, which replaces the destruction lethal damage (CR 704.5g)
  or deathtouch (CR 704.5h) causes.

With the switch on, such a creature's `CombatDamageLimit` reads as 0, the
limit every combat kill test already reads (`damage_limit.go`, #7610), so
no combat damage kills it. What a trampler assigns past it is unchanged, as
for any prevention (CR 702.19b). Off: `heuristic-without:CombatSeesShields`.

| run | games | branch wins | share (95% CI) | pairs same / split | suite |
|---|---:|---:|---|---|---|
| `boteval strength --tables all --seeds 24 --current heuristic --baseline heuristic-without:CombatSeesShields`, develop `03835e4451` plus the change | 240 | 120 | 50.0% (43.7–56.3%), Elo +0 | 0 / 120 | — |
| `boteval strength --seeds 4` vs the pin `7f9090ce8b6f`, develop `03835e4451` | 24 | 14 | 58.3% (38.8–75.5%), Elo +58 | 6 (4/2) / 6 | 2760 / 2956 |
| the same, branch (every game the same winner on the same turn) | 24 | 14 | 58.3% (38.8–75.5%), Elo +58 | 6 (4/2) / 6 | 2759 / 2956 |

The card dump is `work/s82-cards` with its `reversible_card` printings
flattened to their first face. In the head to head every deal split, so the
deck decided each game and the switch changed no result: few curated decks
put a shield counter on a creature or regenerate before damage. The change
is kept because it removes a clearly wrong decision, an attack or a block
that expects to kill a creature its shield keeps, and changes no game.

Tests (`aiseat/heuristic`, `combat_shields_test.go`): the bot no longer
swings a 2/2 deathtoucher into a 5/5 with a shield counter or a
regeneration shield up, and still swings into one that can't be
regenerated. It no longer blocks a shield-countered 3/3 with its 3/3 at 30
life. With the switch off, each takes the old line.

Suite: `judged-53e415cb-1234-s2` becomes a known miss. The bot now reads
its shielded Bane of Progress as surviving and puts it on Curator Beastie
for a free kill (+9.82). The judged plan puts it on Titania, Nature's Force,
the other 6/6 attacker, and double-blocks Beastie with Genesis Hydra and
Ranging Raptors. The bot's line makes the same two kills with the attackers
swapped, and neither attacker is a commander. Before the switch, the bot read
Bane as trading and took the accepted double block on Beastie.
