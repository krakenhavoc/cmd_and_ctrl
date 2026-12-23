# A damage amplifier (#6638, S75)

judged-57d52b68-1157-s2: Purphoros, two Goblins and five mana, Torbran,
Thane of Red Fell beside Fable of the Mirror-Breaker in hand, and the
bot cast Hellrider. Torbran now declares `DamageBonus` (and Fiery
Emancipation, City on Fire, Twinflame Tyrant, Angrath's Marauders and
Gisela, Blade of Goldnight their multipliers), and `Config.DamageAmplifiers`
counts it in combat, the kill search and the cast price (bot.md
[A damage amplifier](../bot.md#a-damage-amplifier-6638-s75)). The judged
position's view is frozen without the declaration, so it stays a known
miss; `damage-amplifier-57d52b68-1157-s2` is the same board with
today's view of the card, and passes (the pin misses it).
`damage_bonus_test.go` pins Torbran before the swing as a kill, his
bonus on Purphoros's enter damage, ×3 then +2 with two amplifiers, and
the cast price by the sources he adds to.

Measured on develop `fc6fbe719` plus the change, 2026-12-18 UTC, decks
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, lockstep, rotation, Wilson 95% intervals, no stalls:

| run | tables, seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head against `heuristic-noamplifiers` | curated A (Torbran's), mkc and otc precons (Gisela, the Marauders), 1000–1015 | 96 | 49 / 47, 51.0% (41.2–60.8), Elo +7 (−62 to +76) | 3 / 2, 43 split |
| against the pin, with the change | curated, 1000–1023 | 144 | 85 / 59, 59.0% (50.9–66.7), Elo +63 | 18 / 5 |
| against the pin, without it (`heuristic-noamplifiers`) | curated, 1000–1023 | 144 | 86 / 58, 59.7% (51.6–67.4), Elo +68 | 18 / 4 |
| strength suite | | 897 positions | 730 (develop 729 of 896; only the new position changes), the pin 422 | |

Three of the 144 games against the pin differ between the two builds;
the one that flipped first diverges at the pinned seat's pick between
two equal rainbow lands, not at a decision of the change.

**Missed kills.** Each game's decision log was scanned at each seat's
first window of its own first main phase: a kill the kill search sees
there (the all-in swing against the best blocks, a ping finish or a
kill line, the change's amplifiers counted), and no opponent dead by
the end of the turn, is a missed kill. On the same 144 games against the
pin: today's heuristic missed 9 with the change and 9 without, 2 and 2
of them in games it lost; the pin missed 26 and 25. Both of the
heuristic's misses in lost games were a sweep cast before a swing that
killed, which #6724's next slice takes on.
