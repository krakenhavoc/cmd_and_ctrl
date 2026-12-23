# A one-shot permanent cracked with spare mana (#6759, S75)

`CrackOneShots` (`one_shot.go`, [bot.md](../bot.md)): a permanent whose only
use is to sacrifice itself (Wayfarer's Bauble) costs nothing to its own row
in the leftover windows, and the row is taken like a mana sink there. All
runs on develop `fc6fbe719` plus the change, decks from the `work/s82-cards`
dump with its 35 `reversible_card` printings flattened, lockstep, rotation,
`--block-grace 0`, turn budget 60, 2026-12-18 UTC.

**Activations.** All four seats on one policy, 16 games on each of the
three precon tables that hold the Bauble (dsc, m3c, otc), seeds
30000–30015. The arena's per-card counts, seat-games in which the Bauble's
row was offered and used:

| table | with the change | without (`heuristic-keeponeshots`) |
|---|---:|---:|
| dsc | 6 of 9 | 1 of 9 |
| m3c | 2 of 2 | 1 of 2 |
| otc | 6 of 7 | 2 of 7 |
| **all** | **14 of 18** | **4 of 18** |

**Games.** Wilson 95% intervals; a pair is the two seatings of one deal.

| run | seeds | games | current / other | share | pairs won both ways |
|---|---|---:|---|---|---|
| head to head, `--tables` dsc, m3c, otc `--baseline heuristic-keeponeshots` | 1000–1007 | 48 | 23 / 25, 47.9% (34.5–61.7) | 0 / 1 |
| against the pin, curated tables | 1000–1007 | 48 | 30 / 18, 62.5% (48.4–74.8), Elo +89 | 6 / 0 |
| develop against the pin, same deals | 1000–1007 | 48 | 30 / 18, identical | 6 / 0 |

The games are noise: a land a turn earlier from a one-mana artifact is a
small edge. It is kept because it removes a clearly wrong decision (the
Bauble kept with the turn's mana unused) with no regression. The suite is
731 of 897 with the change, as on develop `6558dff72` after the rebase (the
pin 422), and the
`leftover-discard-302cc15d-1880-s0` position still casts Thrill of
Possibility before the Bauble, because the Bauble waits as a sink.
