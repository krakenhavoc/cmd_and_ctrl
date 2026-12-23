# A crew priced by the Vehicle's attack (#6663, S75)

`Config.PriceCrewAttacks` ([bot.md](../bot.md)). The round 7 sweep dealt 48
Commander decks from the `work/s82-cards` dump (35 `reversible_card`
printings flattened): a commander from the top 400 EDHREC-ranked catalog
legends, 63 catalog spells and 5–10 catalog lands in its identity, weighted
to EDHREC rank. 144 all-heuristic games on 12 tables of four (seeds
7000–7511 and 8000–8511, lockstep, rotation) cast ten different Vehicles and
crewed none, in 0 of 34 seat-games with a crew on offer.

All runs below: develop `e8315367a` plus the change, two chairs of each
policy, every deal in both seatings, lockstep, rotation, 2026-12-16 UTC,
no stalls. The Vehicle tables are the 12 dealt decks that hold a Vehicle.

| run | seeds | games | current / other | share (95% CI) | Elo (95% CI) | pairs won both ways |
|---|---|---:|---|---|---|---|
| against `heuristic-nocrewattacks`, Vehicle tables | 11000–11023 | 144 | 70 / 72 | 49.3% (41.2–57.4) | −5 (−62 to +52) | 7: 3 current, 4 other |
| against `heuristic-nocrewattacks`, curated tables | 1000–1031 | 192 | 96 / 96 | 50.0% (43.0–57.0) | +0 (−49 to +49) | 0 (all 96 split) |
| against `heuristic-pinned`, curated tables | 1000–1031 | 192 | 110 / 82 | 57.3% (50.2–64.1) | +51 (+2 to +101) | 40: 27 current, 13 pinned |

The curated tables hold no Vehicle, and every deal there split the same
way with the switch on and off, so develop against the pin is the same
110 / 82 on these seeds. With the switch on, 24 all-heuristic games on the
Vehicle tables crewed in 11 of 27 seat-games with a crew on offer (34
crews; it was 0 of 34). In three decision-logged games, both crews were
followed by an attack with the Vehicle, and Brotherhood Vertibird was not
crewed (−1.80) by a creature that attacked for more. The strength suite is
335 of 355 with the switch on and off. The games are noise, and the change
is kept for the decision it fixes.

**The crew payment (round 9).** The enumerator's one crew payment took the
creatures with the most power first, so Smuggler's Copter's crew 1 tapped
the 5/5 that would have attacked. A crew one creature can pay is now paid
with the cheapest one to tap, summoning-sick first (`legal.crewPayment`).
On 12 decks dealt from the dump with two to seven Vehicles each (three
tables, 8 games each, seeds 11000, 11100 and 11200 onward, the same
deals for both builds, lockstep, rotation), crews were taken in 39 of 62
seat-games with one on offer (63%), against 32 of 64 (50%) on develop
`800e46342`, and 108 crews against 62. `boteval strength --seeds 16`
against the pin: 59 / 37, Elo +81 (+10 to +152), the same winner in all
96 games as develop on the same deals. The suite is unchanged (518 of
566).
