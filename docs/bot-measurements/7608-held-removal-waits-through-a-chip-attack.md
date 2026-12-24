# Held removal waits through a chip attack (#7608, S75)

`Config.HoldThroughChip` (`hold_chip_attack.go`): an attacker at the bot no
longer lets held instant removal go while its hit costs no more than
`PassThreshold` (0.25) on the life curve, which is one or two damage at a
healthy life total. Before, any attacker did, and Infernal Grasp went at a
1/1 Goldvein Hydra on turn 2 at 40 life. Two reprices of the Hydra had
failed (#6700). The price was not the fault: the combat exemption never
asked what the combat cost. No creature's price changed.

Measured on develop `639a9ca084` with the change, Scryfall default cards of
2026-12-23 with `reversible_card` printings flattened, lockstep, rotation,
turn budget 60, curated tables, seeds 1000–1023.

| run | games | result |
|---|---:|---|
| head to head against `heuristic-without:HoldThroughChip` | 144 | 72 / 72, 50.0% (41.9–58.1); deals won in both seatings 1 / 1, 70 split |
| against the pin, with this switch and `CleanupKeepsAnswer` on | 144 | 98 / 46, 68.1% (60.1–75.1), Elo +131 |
| against the pin, both switches off | 144 | 98 / 46, the same share; 136 games the same winner on the same turn |

Strength suite: 2163 / 2635 with the switch on, 2161 with it off (both with
`CleanupKeepsAnswer` off). Two answers changed, both from the judge's reject
to the judge's pick: `judged-199558c5-208-s2` (the Hydra) and
`judged-c8e108c7-284-s1` (Cyclonic Rift at an attacking 2/1 at 39 life,
listed under #6719), which the rule was not written for. The off side was
run with the switched `Config` in a test, since `boteval strength --current`
does not reach the suite.

What became of the held card, over 24 curated games (seeds 1000–1003) and 96
precon games (seeds 1000–1007) against the pin: the rule held five cards.
Four later went at a different target: Path to Exile at Adeline, not Thalia;
Rapid Hybridization at Avenger of Zendikar, not Yawgmoth; Resculpt at
Scrawling Crawler, not Haywire Mite; Putrefy at Valgavoth, not a face-down
creature. Swords to Plowshares went at the same Stonecoil Serpent two turns
later. All five were cast.

What the games cannot show: the rule fires about once in 25 games, so the
even head to head says it does no visible harm, not that it wins games.

The Hydra position's frozen view was given `dies: true` on the Hydra's death
row, which the catalog now declares. A triggered row that does not say when
it fires is taken for a combat damage trigger, so without it the Hydra would
still be answered.
