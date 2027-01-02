# At a Star table, no chip attack at an ally of convenience (#10183, S75)

`Config.StarAllyChipAttacks` (`star_ally_chip.go`; off = `heuristic-without:StarAllyChipAttacks`)
is on in `DefaultConfig` and off in `BaselineConfig`. The field is in
`config_general.go`, after `StarAllyRemoval`.

**What changes.** ADR 0252 §6 has the bot attack an ally only with a lethal swing at a
racing ally, or once the aggression rotation turns to that ally. The attack pricer still
paid an ally of convenience (both of its own enemies still in) "undefended" and "free
damage" above zero. `bufferSafeMoves` now drops every attack at such an ally unless it is
the rotation's focus or the attacker's own attack triggers price above zero. A racing ally,
planeswalker and battle attacks, and every other table are unchanged. A kill at an ally of
convenience was already spared (`StarSparesAllies`).

**Unit test.** `star_ally_chip_test.go` pins seed 17230201's round 4: Y'shtola, Night's
Blessed with its enemies at 38 and 40 behind untapped 4/4s. With the switch off it swings
at an ally ("undefended (threat ×0.25) …, free damage (+0.03)"); with it on it holds back.

**Star games.** `boteval arena --star --rotate --lockstep --block-grace 0 --turn-budget
40`, decks simic-ramp, izzet-spellslinger, mono-black-aristocrats, gruul-counters and
esper-control (#9888's table), seeds 10183000–10183019, on develop `27e34fd38` plus this
change. Played twice with the policies swapped on every deck: seating A has the switch on
for simic-ramp, mono-black-aristocrats and esper-control, seating B for izzet-spellslinger
and gruul-counters. 40 games, 0 stalls, every game ended by `star_enemies_out`.

| | switch on | switch off |
|---|---|---|
| seat-games won (a Star game can have two winners) | 45 of 100: 45.0% (35.6–54.8) | 42 of 100: 42.0% (32.8–51.8) |
| attacks at an ally of convenience | 4 | 49 |
| attacks at a racing ally | 46 | 52 |
| attacks at an enemy | 543 | 463 |

Attacks are counted from the arena's pressure records by the attacking seat's policy; an
ally counts as racing once one of its own enemies is on 0 life. Deals one policy won in
both seatings: 1 on, 0 off, 19 split.

**Kept** because it removes a clearly wrong decision (damage that wins the bot nothing,
ADR 0252 §6) and the games lean its way with nothing regressing. The 40 games can't show a
significant gain on their own.

## The attack-trigger exception needs no safe enemy swing (#10453)

**What changes.** The exception for an attacker whose own attack triggers price above zero
(`starChipForTrigger`) now keeps the ally attack only when no attack by the same creature at
another player the bot may attack (an enemy, or a racing ally) earns at least the same
triggers as safely. Safely means no blocker there, or none that profits blocking alone and no
gang that kills it (`safeSwingAt`). Star seed 20410300 seq 764 (data204): Adeline,
Resplendent Cathar (6/4) went at an ally on 40 "(attack triggers +2.00)" while an enemy held
only a 1/3 and a 2/2. Her "whenever you attack" Human comes whichever player she attacks.

**Unit tests.** `star_ally_chip_test.go`: at that board the bot now attacks the enemy
("blockers can't profit … (attack triggers +2.00) (+4.87)") instead of the ally ("undefended
(threat ×0.38) … (+2.68)"). With a 4/4 in the way, so that no enemy swing is safe, it still
chips the ally for the trigger.

**Star replays.** data204's three Star tables, seeds 20410100–04, 20410200–04 and
20410300–04, `--star --rotate --lockstep --block-grace 0 --turn-budget 40`, all heuristic,
develop `bf29be910` with and without this change. 14 of 15 games were identical. The one that
changed is the issue's seed 20410300: the same winner (dsc-death-toll) on turn 12 instead of
turn 21, and no attack at an ally of convenience (develop's build made one). The suite scores
2913 / 3097 on both builds, with 0 new misses. Four-seat games are unaffected, because the
path only runs at a Star table.
