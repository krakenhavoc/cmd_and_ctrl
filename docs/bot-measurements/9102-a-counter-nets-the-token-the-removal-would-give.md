# A counter nets the token the removal would give (#9102, S75)

`Config.CounterNetsRemovalGift` (`counter_forgone_gift.go`; off =
`heuristic-without:CounterNetsRemovalGift`) takes a removal spell's declared
`returns` (Pongify's 3/3, Stroke of Midnight's 1/1, Path's land) off the save
a counter at that removal is credited with. The gift is never more than the
save.

Develop `c0f503768`. Cards come from the `work/s82-cards` dump, with its 35
`reversible_card` printings flattened and art-series rows dropped. Local Go
1.27.5, no docker.

| measurement | result |
|---|---|
| head to head, `boteval strength --tables curated --seeds 8 --baseline heuristic-without:CounterNetsRemovalGift` | 24 / 48, 50.0% (36.4–63.6%), Elo +0; pairs 0 same / 24 split |
| head to head, `--tables precon --seeds 4`, same baseline | 24 / 48, 50.0% (36.4–63.6%), Elo +0; pairs 0 same / 24 split |
| `boteval strength --tables curated --seeds 4` vs the pin `7f9090ce8b6f` | 14 / 24, 58.3% (38.8–75.5%), Elo +58, the same 24 games and winners as develop (14 / 24) |
| strength suite | 2768 / 2959 on the branch and on develop, 0 new misses |

No strength game's winner changed, so the games show no difference. The case
for the switch is the two audit windows. The audit was 24 lockstep four-seat
games, `--rotate --block-grace 0 --turn-budget 40`, seeds 2530000–007
(esper-control, izzet-spellslinger, mono-blue-artifacts, wubrg-dragons) and
2530100–107 (esper-control, simic-ramp, mono-red-aggro, golgari-reanimator).
Both tables were replayed on the branch:

| window | develop | branch |
|---|---|---|
| 2530005 turn 10: Pongify at esper-control's Baleful Strix | Force of Negation, pitched, +1.03 | passes (−3.32), takes the Ape |
| 2530103 turn 14: Stroke of Midnight at simic-ramp's Ornithopter of Paradise, heads-up | Swan Song, +1.00, gives the caster a 2/2 flier | passes (−0.45), takes the Human |

On replay, 14 of the 16 games had the same winner on the same turn. 2530005
changed after the Force of Negation it kept: esper-control won on turn 13,
where izzet-spellslinger had won on turn 14. 2530102 had the same winner a
turn later.

Unit tests (`counter_forgone_gift_test.go`):

- `TestCounterKeptOffPongifyAtASmallCreature9102` fails with the switch off.
- `TestCounterStillAtPongifyAtABigCreature9102` checks that Pongify at a 7/7
  is still countered.
