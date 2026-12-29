# A sacrifice costs the mana it grants (#9899, S75)

`Config.SacrificeReadsGrantedMana` (`granted_mana.go`; off =
`heuristic-without:SacrificeReadsGrantedMana`) is on in `DefaultConfig` and off in
`BaselineConfig`. The field is in `config_mana.go`, after `PriceSpareManaSources`.

**What changes.** A sacrifice is charged `Weights.ManaPerExtra` for each mana a turn the
bot's other permanents lose with the mana rows it grants (`ManaAbilityView.GrantedBy`).
The spare-rock test leaves those rows out of the mana left after it. Before, Deadly
Dispute priced sacrificing Ring of Unity and sacrificing Arcane Signet at +1.20 each
(seed 2930701, turn 11).

**Head to head.** `boteval strength --baseline heuristic-without:SacrificeReadsGrantedMana
--no-suite`, on develop `fbb733bd6` plus this change: lockstep, rotation, turn budget
60, each deal in both seatings. The Nauctis table used a copy of the `work/s82-cards`
dump in which two cards that dump names by their old names, Xeketh, Revenist Faithful and
The Noble Serpent, are renamed by oracle ID, as bot293 did.

| tables | games | switch on wins | share (95% CI) | deals won by one side in both seatings |
|---|---:|---:|---|---:|
| preview-nauctis-sea-monsters, simic-ramp, mono-black-aristocrats, izzet-spellslinger, seeds 1000–1023 | 48 | 24 | 50.0% (36.4–63.6) | 0 of 24 |
| curated, seeds 1000–1007 | 48 | 24 | 50.0% (36.4–63.6) | 0 of 24 |
| **all** | 96 | 48 | 50.0% | 0 of 48 |

Every deal played the same game with the switch on and off. A sacrifice that can take a
mana grantor is rare even on the Nauctis table, where the Ring was cast 3 times in 12
games in bot293's audit. So the games show no harm and can't show a gain.

**Against the pin.** `boteval strength --seeds 4`: 14 of 24 (58.3%, 38.8–75.5), the
same 24 games as develop `fbb733bd6`. The suite is 2804 of 2993 with 0 new misses, the
same as develop.

**Kept** because it replaces a wrong price (the Ring sacrificed at a plain rock's cost)
with what the board shows, and nothing regresses. The cast half of #9899 and the removal
of an opposing grantor are still open.
