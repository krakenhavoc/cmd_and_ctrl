# Entomb prices every creature card at its worth with a mass return in hand (#9138, S75)

**Change.** `GraveyardPickMassReturn` (`graveyard_pick_mass.go`), on in
`DefaultConfig()`, off in `BaselineConfig()` and with
`heuristic-without:GraveyardPickMassReturn`. While the bot holds a mass return it can
cast (Living Death, which declares `returns_graveyard_creatures`, in hand or in the
graveyard with a flashback), each creature card a search or a look puts into its
graveyard is worth its whole returned worth. Before, a creature no better than the
graveyard's best was a backup target at a quarter of its worth, as for a targeted
reanimation that returns one creature.

**The miss.** Seed 25520003 (`mono-black-aristocrats, esper-control,
golgari-reanimator, orzhov-aristocrats`, rotated), turn 13, seat 3: Living Death in
hand, Wurmcoil Engine, Butcher of Malakir, Warren Soultrader and Midnight Reaper in the
graveyard. Entomb took Dread Return (5.96) over Sheoldred, the Apocalypse (1.97) and
Gray Merchant of Asphodel (1.95). With the switch, replaying the logged window:
Sheoldred 7.86, Gray Merchant 7.79, Dread Return 5.96. A targeted reanimation in hand
keeps the old pick (`graveyard_pick_mass_test.go`).

**Games.** Develop `c0f503768` plus this change, the change in two chairs against
`heuristic-without:GraveyardPickMassReturn` in the other two, then the chairs swapped
on the same seeds. Lockstep, block grace 0, turn budget 40, cards from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened. No stalls.
Wilson 95% intervals.

| table | seeds | games | current wins | pairs (current / other / split) |
|---|---|---|---|---|
| mono-black-aristocrats, golgari-reanimator, esper-control, orzhov-aristocrats | 91380000–011 | 24 | 12 / 24, 50.0% (31.4–68.6) | 0 / 0 / 12 |
| mono-black-aristocrats ×4 (Living Death, Entomb and Vile Entomber in every chair) | 91382000–023 | 48 | 24 / 48, 50.0% (36.4–63.6) | 0 / 0 / 24 |

Every deal played the same game in both seatings. Replaying the 256 library-pick
windows logged in 32 all-heuristic games (seeds 25500000–009, 25510000–009,
25520000–011) with the switch on and off changes exactly one decision, the window
above.

**Strength.** `boteval strength --tables curated --seeds 4` against the pin
`7f9090ce8b6f`: 14 / 24, 58.3% (38.8–75.5%), Elo +58, pairs 3 / 1 / 8, the same 24
games as develop. Suite 2768 of 2959 on both, 0 new misses.

**What the games can't show.** An Entomb with Living Death already in hand is rare,
so the games rule out a regression and nothing more. The switch is kept because it
removes a clearly wrong pick, shown by the unit tests and the logged window.
