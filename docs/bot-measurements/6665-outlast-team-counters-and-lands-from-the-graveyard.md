# Outlast, team counters and lands from the graveyard (#6665, #6809, S75)

`PriceSorcerySourceCounters`, `PriceGraveyardLands` and Leyline of
Abundance's `team_counters` under `PriceTeamCounters`
([bot.md](../bot.md)). Develop `89426c2cd` plus the change, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
lockstep, rotation, `--block-grace 0`, turn budget 60, 2026-12-18 UTC.

**Head to head.** `boteval arena` on blc-peace-offering (Abzan Falconer),
golgari-reanimator, jund-landfall and dsc-death-toll (Aftermath Analyst),
seeds 2000–2023, run twice with the policies' chairs swapped
(`heuristic,heuristic-noengines7,…` then `heuristic-noengines7,heuristic,…`),
so each policy plays every deck on every deal. Wilson 95% interval:

| run | games | current / other | share | pairs won both ways |
|---|---:|---|---|---|
| head to head, `heuristic-noengines7` | 48 | 23 / 25 | 47.9% (34.5–61.7) | 0 / 1, 23 split |
| against the pin, curated, seeds 1000–1023 | 144 | 99 / 45, 68.8% (60.8–75.8), Elo +137 | | 32 / 5 |
| develop against the pin, same deals | 144 | 99 / 45, identical | | 32 / 5 |

The curated tables hold none of the cards, so the pin run is an exact
mirror. The suite is 826 of 1007 with and without (judged 500 of 681),
no new misses.

**Activations.** Aftermath Analyst with the change was used in 5 of 20
seat-games offered, against 5 of 19 without. The flat price took it at
+0.20 with or without lands in the graveyard; the declared price takes it
when the lands are worth the 1/3 it sacrifices (a mana deficit, a
landfall payoff), is −0.25 with no land there, and −1.7 to −3.1 late
with two or three lands and nothing to spend them on, where a land is
worth only `Weights.ManaSource`. Abzan Falconer's outlast was offered in
only 5 windows in 24 games, all before combat, where the attack it gives
up outprices the counter; `TestOutlastPutsItsCounterAfterCombat` is the
window it now takes. Noise in games; kept because it removes the flat
price that returned no lands and never grew a sorcery-speed creature,
with no regression.
