# A fog hold counts only the blockers that stay home (#8274, data94)

data94 (#3615) played 24 all-heuristic four-seat precon games on develop
`c07379fcd`. **In seed 9494300, round 10, the `blc-peace-offering` seat at 12
life tapped out for Commander's Sphere and Ms. Bumbleflower over a held Riot
Control, attacked with all three of its creatures, and died the next turn to
heuristic1's 19 power with the fog in hand.** `attackReach` had read that
board as 11: it halves an opponent's non-evasive power whenever the bot has a
creature, including the creatures the bot is about to attack with.

**The owner's decision (2026-12-25):** in a main-phase fog hold, a creature
the bot can attack with this turn (no vigilance, not summoning sick) is not
counted as a blocker that stays home.

**The change.** `Config.FogHoldSkipsAttackers` (`fog_hold_blockers.go`; off is
`heuristic-without:FogHoldSkipsAttackers`). The holds against an attack
(`shieldHoldValue`, `halfLifeFogHold`, `attackBounceHoldValue`) read the reach
through `heldAttackReach` and `heldLethalReach`. On the bot's own turn in its
first main phase or beginning of combat, a creature that `couldAttack`
(untapped, not summoning sick, some power, no defender) and has no vigilance
is not a blocker; the half-blocked reading applies only when some other
creature is home. After combat, and for `attackReach`'s other readers (a life
payment's price, a fetch), nothing changes. No ADR, no wire or catalog change.

| measurement | result |
|---|---|
| unit tests (`fog_hold_blockers_internal_test.go`) on the new position `judged-4b5ac5e0-1520-s0` (seed 9494300 replayed on roll-up 102 `f517d34bb`; the same decision moved from data94's seq 1517 at 12 life to seq 1520 at 11, against 17 power) | on: Pass priority, Riot Control's {2}{W} kept. Off: Cast Ms. Bumbleflower. Guards: vigilance and summoning sickness keep a creature home; after combat every creature counts |
| head to head, two seats on vs two off, `boteval arena --rotate --lockstep --block-grace 0 --turn-budget 40 --oracle-text`, `GOMAXPROCS=1`, flattened `work/s82-cards` dump, both seatings of each deal | `blc-peace-offering, otc-most-wanted` ×2, seeds 8274000–015: on 16 / 32, 50.0% (Wilson 33.6–66.4), 16 deals split, all 16 played the same game in both seatings. data94's T3 (`blc-peace-offering, lcc-blood-rites, m3c-tricky-terrain, mkc-deep-clue-sea`), seeds 8274100–115: on 15 / 32, 46.9% (30.9–63.6); same policy won both seatings: on 0, off 1, 15 split; 14 of 16 deals played the same game. All: 31 / 64, 48.4% (36.6–60.4), 0 stalls. Noise |
| the two deals that changed | 8274106: at 36 life against about 60 power the on seat holds Riot Control over Ms. Bumbleflower (seq 1233), casts it against a lethal attack in turn 8 (+18.74), and dies to the same board a turn later; off, the game goes another way and that seat wins. 8274110: off won one seating, on the other |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f` | identical to the switch off game for game: 15 / 24 (62.5%, 42.7–78.8%), Elo +89, pairs 5 (current 4, pin 1) / 7 split, 0 stalls |
| strength suite | 2893 → 2894 positions: 2689 / 2894 pass, the new position passes (off it misses), 0 new misses |

Kept because it is the owner's rule and removes a clearly wrong decision (the
hold read a board that kills the bot as one that doesn't, from blockers the
bot then attacks with), with no regression in games or the suite. The games
can't show its value well: a fog hold against a lethal or half-life board
comes up a few times a game at most, and only for a deck holding a fog.
