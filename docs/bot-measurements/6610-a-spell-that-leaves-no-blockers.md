# A spell that leaves no blockers (#6610, S75)

judged-c8901cf4-1735-s0: a 10/10 flying Anya facing a seat at 9 behind
three flying chump blockers, with Taunt from the Rampart in hand, and
the bot cast Havoc Eater. Taunt now declares `OpponentsCantBlock`, and
`Config.CantBlockSpells` makes it a piece of the kill search whose
line's attack meets no blockers (bot.md
[A spell that leaves no blockers](../bot.md#a-spell-that-leaves-no-blockers-6610-s75)).
The judged position's view is frozen without the declaration, so it
stays a known miss. `cant-block-c8901cf4-1735-s0` is the same board
with today's view of the card. It passes; the pin misses it.
`judged-1689e581-1531-s3`, Taunt then Tectonic Giant's attack trigger,
still misses: an attack trigger's damage is not counted in a swing.

Measured on develop `fc6fbe719` plus #6638's slice and this change,
2026-12-18 UTC, on the precon table that holds Taunt (mkc), seeds
1000–1023, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, lockstep, rotation, Wilson 95%
intervals, no stalls:

| run | games | result | deal pairs won both ways |
|---|---:|---|---|
| head to head against `heuristic-nocantblock` | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0 | 0 / 0, 24 split |
| against the pin | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0 | 2 / 2, 20 split |
| strength suite | 898 positions | 731 (+1, the new position; no other change), the pin 422 | |

The head to head is a mirror: Taunt is in one deck of the table, and no
game turned on it. The change is kept for the judged decision it fixes,
with no regression.
