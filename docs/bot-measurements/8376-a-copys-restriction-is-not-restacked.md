# A copy's restriction is not restacked (#8376, data101)

data101 (#3615, round 11 A) played 24 all-heuristic four-seat precon games on
develop `f517d34bb` (roll-up 102). Its settings, seeds and tables are in
[8375-an-enters-mill-keeps-the-library.md](8375-an-enters-mill-keeps-the-library.md).

**The miss.** Seed 10110500, a Planechase table (`m3c-eldrazi-incursion,
mkc-revenant-recon, mkc-blame-game, lcc-blood-rites`). heuristic0
(`m3c-eldrazi-incursion`) controlled three Endbringers. In its own precombat
main in round 10, at 15 life, it activated "{C}, {T}: Target creature can't
attack or block this turn" at Ancient Stone Idol three times in a row:

| window | Idol (again) | other picks on offer |
|---|---:|---|
| first | +13.09 | Clavileño, First of the Blessed +10.00, Vampire Demon +8.47 |
| second, the first on the stack | +13.09 | the same |
| third, two on the stack | +13.09 | the same |

Only the first lock does anything. In round 11 it did the same twice at
Skeleton Crew (+128.34 each) over Vampire Demon (+10.83), and in round 9 twice
at Patron of the Vein.

`own_stack.go`'s `repeatsOwnStackItem` (#6750) prices a repeat of the bot's
own pending activation below a pass, but it matched only the same source, and
`restackPick` let every until-end-of-turn pick through as one that stacks.

**The change.** `Config.RestacksAcrossCopies` (`own_stack.go`'s
`repeatsOwnStackItem` and the new `restrictionPick`; the field is in
`config_stack.go` after `GrantsOnStack`; off is
`heuristic-without:RestacksAcrossCopies`). A pending item from another
permanent the bot controls, with the same row label and the same picks,
counts as the same activation. A pick the row only restricts until end of turn
counts as one a second resolution adds nothing to: harm with no power or
toughness change, no X and no damage. A shrink and a ping still stack.

| run | result |
|---|---|
| unit tests (`restack_copies_test.go`) | the second copy's lock at the Idol is priced below a pass, and its lock at Clavileño is not. With the switch off the Idol lock is priced as before. A second copy's -1/-1 is still priced |
| data101's seed 10110500 replayed (`--games 1 --seed 10110500 --rotate --planechase`) | develop reproduces the game. On the branch, round 9 locks Patron of the Vein and Vampire Demon, round 10 the Idol, Clavileño and Vampire Demon, and round 11 Skeleton Crew and Vampire Demon. Same winner (`mkc-blame-game`), same 16 rounds |
| head to head, two `heuristic` against two `heuristic-without:RestacksAcrossCopies`, both seatings, rotation off, `--planechase`, seeds 10119200–215 on 10110500's table | 16 / 32, 50.0% (Wilson 33.6–66.4). All 16 deals split, 0 stalls |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f`, branch and develop `f517d34bb` | the same game for game (24 of 24): 15 / 24, 62.5% (42.7–78.8), Elo +89, pairs 5 (current 4, pin 1) / 7 split, 0 stalls |
| strength suite | 2688 / 2893 on both, 0 new misses |

Three copies of one activated row on one side is rare, so the games can't
separate the two sides. The change is kept because it removes a clearly wrong
decision (mana and taps spent for nothing, with other blockers unlocked) and
regresses nothing.
