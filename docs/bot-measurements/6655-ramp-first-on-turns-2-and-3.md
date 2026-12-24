# Ramp first on turns 2 and 3 (#6655, #6625, S75)

The owner's decision of 2026-12-21 (ADR 0126 §2's amendment of that
date): on the bot's own turns 2 and 3 a mana rock or a ramp spell goes
before a small creature, or before removal aimed only at small
creatures, and a real threat is still answered (`ramp_first.go`,
`Config.RampFirstEarly`, `heuristic-norampfirst` without it).

Measured on develop `47423f476` (the curated runs on `7e6c6e377`),
2026-12-21 UTC, the mixed tables M1–M8 of #6850 and the curated tables A–C, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, lockstep, rotation, both seatings
of every deal, Wilson 95% intervals, no stalls:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head against `heuristic-norampfirst` | 96000–96012 | 208 | 109 / 99, 52.4% (45.6–59.1), Elo +17 (−30 to +64) | 5 / 0, 99 split |
| against the pin, switch on | 96100–96103 | 64 | 36 / 28, 56.2% (44.1–67.7), Elo +44 | 8 / 4, 20 split |
| against the pin, switch off | 96100–96103 | 64 | 34 / 30, 53.1% (41.1–64.8), Elo +22 | 7 / 5, 20 split |
| against the pin, switch on, curated A–C (`--seeds 24`) | 96200–96223 | 144 | 87 / 57, 60.4% (52.3–68.0), Elo +73 | 27 / 12, 33 split |
| against the pin, switch off, curated A–C | 96200–96223 | 144 | 85 / 59, 59.0% (50.9–66.7), Elo +63 | 26 / 13, 33 split |
| strength suite, on develop `7e6c6e377` | | 1,040 positions | judged 573 / 685 (571 off), no new misses | |

The head to head is noise on its own, but every deal that one policy won
in both seatings went to ramp first. The two judged windows it was built
for, `judged-a7a7de1a-261-s1` (Mind Stone over Arc Trail at an X=1
Goldvein Hydra) and `judged-ad718dd3-369-s2` (Arcane Signet or Nature's
Lore over Goldvein Hydra for X=1), now pass and left `known-misses.txt`.
