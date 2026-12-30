# A mana grant priced in hand (#9899, S75)

The cast half of #9899 ([what it does](../bot/9899-a-mana-grant-priced-in-hand.md)), under
`Config.SacrificeReadsGrantedMana`. Measured on develop `3c248f5fd` (roll-up 189) plus
this change. For the head to head and the logged games, a local build added a throwaway
switch that turns off only this half (`CastReadsGrantedMana`, not committed), so the
"without" side is develop's price.

**Unit position** (`granted_mana_cast_test.go`): Ring of Unity in hand with seven lands,
a plain artifact and an Arcane Signet out. +3.80 with its grant read against +2.30 with
it ignored. A lone Ring (a {C}{C} rock) keeps +2.30, its price as a seven-mana artifact.

**Head to head.** `boteval strength --baseline heuristic-without:CastReadsGrantedMana
--no-suite --tables preview-nauctis-sea-monsters,simic-ramp,mono-black-aristocrats,izzet-spellslinger
--seeds 24 --seed 3730000`: lockstep, rotation, turn budget 60, each deal in both
seatings. The dump is a copy of `work/s82-cards` with Xeketh, Revenist Faithful and The
Noble Serpent renamed by oracle ID, as bot293 did.

| table | games | with it | share (95% CI) | deals won by one side in both seatings |
|---|---:|---:|---|---:|
| Nauctis, seeds 3730000–3730023 | 48 | 24 | 50.0% (36.4–63.6) | 0 of 24 |

**Where it fires.** Twelve four-seat all-heuristic games on the same table (`boteval
arena --lockstep --rotate --seed 2930500 --games 12`, decision logs on), once with the
change and once without: the Ring was offered twice, in 2 games. With one Signet out the
price stayed +2.80 (a three-mana rock is worth less than the artifact price). With two
artifacts out (3 mana added) it moved from +2.80 to +3.80. The same game came out either
way, and every hand Ring carried `grants_mana` on the wire.

**Against the pin.** `boteval strength --tables curated --seeds 4`: 15 of 24 (62.5%,
42.7–78.8%, Elo +89), the same 24 games as develop `3c248f5fd`, game by game. Suite:
2880 of 3066, 0 new misses, the same as develop.

**Kept** because it replaces a wrong price (Ring of Unity read as an artifact that makes
nothing, whatever it would reach) with what the board says, and nothing regresses. The
games can't show a gain: the Ring is one card in one deck and was offered twice in 12
games.
