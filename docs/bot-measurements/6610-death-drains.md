# Death drains (#6610, #6595, S75)

`judged-ebe19919-1539-s0` (cast Zulaport Cutthroat, Blood Artist and
Carrion Feeder with Teysa out; the bot cast Sorin) is the last
drain-shaped window of #6610. Its flyers already kill the seat at 5, so
the search left it to the attack; the drain line ends that seat and
the one at 11. `Config.DeathDrains` (see [bot.md](../bot.md#death-drains-6610-6595-s75))
counts it, and the position passes. The strength suite's frozen views
carry the new fields (`lose_life_each_opponent`, a drain's target entry,
`death_extra_triggers`, `sacrifice_outlet`) as a live view of the same
window does (120 position files, additive).

On the three curated tables, 32 deals each (seeds 1000–1031), two
seatings, lockstep, develop `45c7c1bab` plus this change, 2026-12-15 UTC,
decks from the `work/s82-cards` dump with its `reversible_card` printings
flattened (and their "A // A" names cut to "A"):

| run | games | current / other | share (95% CI) | Elo (95% CI) | pairs won both ways |
|---|---:|---|---|---|---|
| against `heuristic-nodeathdrains` | 192 | 103 / 89 | 53.6% (46.6–60.6) | +25 (−24 to +74) | 13: 10 current, 3 other |
| against `heuristic-pinned` | 192 | 105 / 87 | 54.7% (47.6–61.6) | +33 (−17 to +82) | 29: 19 current, 10 pinned |

Head to head the two aristocrats decks gain most (mono-black 9 / 6,
orzhov 13 / 11 wins holding the deck) and no deck loses. Against the pin,
develop measured 106 / 86 on the same deals (#6623), so this is level
with it. The suite is 296 of 310 (judged 38 of 52), one more than
develop, with no new misses.

Sanguine Bond (#6595) is not moved: 16 all-heuristic games on table A
(seeds 9100–9115, rotation, lockstep), cast in 2 of the 6 games it was
offered, the same 2 of 6 with `heuristic-nodeathdrains`. The life its
drains gain adds about 1 to its price, short of the creatures it loses
to.
