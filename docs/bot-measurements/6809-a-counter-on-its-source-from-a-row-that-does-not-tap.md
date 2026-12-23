# A counter on its source from a row that does not tap (#6809, S75)

`PriceUntappedSourceCounters` (`source_counter.go`, [bot.md](../bot.md)):
Bristling Hydra's energy row declares its counter and is priced by it.
Develop `fc6fbe719` plus the change, decks from the `work/s82-cards` dump
with its 35 `reversible_card` printings flattened, lockstep, rotation,
`--block-grace 0`, turn budget 60, 2026-12-18 UTC.

**Activations.** All four seats on one policy, 16 games on curated table
B (mono-green-stompy, mono-white-weenie, boros-voltron, wubrg-dragons),
seeds 13100–13115: Bristling Hydra's row was used in 3 of the 3
seat-games it was offered in (7 windows) with the change, and in 0 of 3
(258 windows) without (`heuristic-nofreecounters`).

**Games.** Wilson 95% intervals:

| run | seeds | games | current / other | share | pairs won both ways |
|---|---|---:|---|---|---|
| head to head, curated, `--baseline heuristic-nofreecounters` | 1000–1007 | 48 | 24 / 24, 50.0% (36.4–63.6) | 0 / 0 (exact mirror) |
| against the pin, curated | 1000–1007 | 48 | 30 / 18, 62.5% (48.4–74.8), Elo +89 | 6 / 0 |
| develop against the pin, same deals | 1000–1007 | 48 | 30 / 18, identical | 6 / 0 |

Noise: the Hydra is one card in one deck. The suite is 731 of 897, as on
develop `6558dff72` after the rebase (the pin 422). It is kept because it removes a
clearly wrong decision (598 offers, never taken, in #6809's 320 games).
