# An attack trigger's damage to the defender (#8234, S75)

`Config.SelfAttackDefenderDamage` (`attack_defender_damage.go`, one call
at the end of `lethalCombatWith` in `lethal_search.go`, beside #7638's
`selfAttackDamage`; off = `heuristic-without:SelfAttackDefenderDamage`).
On in `DefaultConfig`, off in `BaselineConfig`. A new purpose field,
`Purpose.DamageDefenderPerType` (wire `damage_defender_per_type`), is
refused off a `self_attacks` triggered row, beside a damage to each
opponent, and when it isn't one lowercase word. Generous Plunderer
declares `artifact`.

**What changes.** "Whenever this creature attacks, it deals damage to
defending player equal to the number of artifacts they control" declared
nothing, so the kill checks read the swing short by that many. With the
switch on, `lethalCombatWith` adds, for each declared attacker in the
swing at the seat being checked with such a row, that seat's permanents
of the type, through the bot's damage amplifiers. Like #7638's damage it
counts only while the attack is still to come.

**The window** (audit bot123, seed 12300605, table `mono-red-aggro,
dsc-jump-scare, wubrg-dragons, mkc-blame-game`, round 8, heuristic1).
Nine Goblins and Purphoros already attacked heuristic3, which was on 7
with a Treasure, Dragonlord Dromoka (lifelink) and The Ur-Dragon.
Goblin Rabblemaster and Generous Plunderer were still offered. Develop
passed ("nothing worth doing"), and heuristic3 lived on 4. The best
blocks (Dromoka on Purphoros, the Ur-Dragon on Rabblemaster) let 11
through, Dromoka gains 5, and the Plunderer's 1 for the Treasure makes
it exactly 7. Replayed on the branch with the row declared, the window
chooses `Attack heuristic3 with Generous Plunderer` ("all-in for the
kill (+26.20)").

| run | games | branch wins | share (95% CI) | Elo | pairs same / split | suite |
|---|---:|---:|---|---:|---|---|
| head to head: two `heuristic` vs two `heuristic-without:SelfAttackDefenderDamage`, `mono-red-aggro, dsc-jump-scare, wubrg-dragons, mkc-blame-game` (12320000–015) and `mono-red-aggro, lcc-blood-rites, boros-voltron, mono-black-aristocrats` (12320100–115), both seatings, `--rotate --lockstep --block-grace 0`, turn budget 40, `GOMAXPROCS=1` | 64 | 32 | 50.0% (38.1–61.9%) | +0 | 0 / 32 | — |
| `boteval strength --seeds 4` vs the pin `7f9090ce8b6f`, develop `4b7e45a1b` (roll-up 90) | 24 | 15 | 62.5% (42.7–78.8%) | +89 | 5 (4/1) / 7 | 2630 / 2848 |
| the same, branch | 24 | 15 | 62.5% (42.7–78.8%) | +89 | 5 (4/1) / 7 | 2630 / 2848 |
| rebased on develop `1440797d8` (after the Config split, #8221): develop | 24 | 15 | 62.5% (42.7–78.8%) | +89 | 5 (4/1) / 7 | 2644 / 2856 |
| the same, branch | 24 | 15 | 62.5% (42.7–78.8%) | +89 | 5 (4/1) / 7 | 2644 / 2856 |

The head to head can't separate the two: every one of its 32 deals
played the same game with the switch on and off. A Plunderer's attack
that the trigger alone makes lethal is rare, and the games show no such
window. Against the pin, every game had the same winner on the same
turn on both builds, and the suite is identical, with 0 new misses.

**Verdict:** kept. It removes a clearly wrong, game-deciding pass, and
nothing measured regressed.
