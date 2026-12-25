# Held removal with several picks keeps its mana (#8045, S75)

**The miss.** data79 played 24 precon games on develop `bbb24f82a` (roll-up
76). In seed 7979307, round 7, seat 3 (`otc-grand-larceny`) held Curtains'
Call ("destroy two target creatures", {3}{B} after undaunted) at Goldspan
Dragon and Lamentation, priced +19.47, for an opponent's turn. It then cast
Keiga, the Tide Star (+7.21) with six of its seven mana, and Curtains' Call
was never cast. `HoldRemovalMana` (#6770) makes held removal a hold card for
`holdup.go`, but only with one pick (`removalHoldPick`), so a two-target
cast had no hold card and nothing kept its mana.

**The change.** `Config.HoldRemovalEveryPick` (`hold_removal_picks.go`): a
held cast whose card targets are all opposing creatures it removes, none a
damage pick, is a hold card at `holdRemovalShare` of its price, and the set
that keeps its mana leaves out every other cast at any of its picks. Off is
`heuristic-without:HoldRemovalEveryPick`.

**Measured** on develop `bbb24f82a` plus this branch:

| measure | result |
|---|---|
| the seed 7979307 window, replayed offline | was `Cast Keiga, the Tide Star`; now `hold up: 4 mana for Curtains' Call (+9.73) over cast permanent (+7.21)` |
| head to head, switch on vs off: two seats each, both seatings (policies swapped on the same decks and seeds), lockstep, turn budget 40, `--block-grace 0`, data79's T3 (`otc-grand-larceny, mkc-blame-game, blc-family-matters, lcc-ahoy-mateys`), seeds 7979400–423 | 24 / 48, 50.0% (36.4–63.6); pairs 0 same / 24 split; 0 stalls. Curtains' Call cast / offered: on 8 / 35, off 8 / 31 |
| `boteval strength --current heuristic --baseline heuristic-without:HoldRemovalEveryPick --tables precon --seeds 4` | 24 / 48, 50.0% (36.4–63.6), Elo +0; pairs 0 same / 24 split; 0 stalls |
| `boteval strength --seeds 4` against the pin | 16 / 24, 66.7% (46.7–82.0), Elo +120; pairs 5 / 1 / 6 split; 0 stalls (develop's numbers) |
| strength suite | 2567 of 2790; develop misses only the new `mana-efc4e4c4-1495-s3` (2566 of 2790) |

`mana-efc4e4c4-1495-s3` is the seed 7979307 window. It accepts a pass or the
Curtains' Call cast, and today's develop casts Keiga there.

**What the games can't show.** Two-target instant removal is rare in the
decks: on the T3 table no deal's winner changed. The fix is kept because it
removes a clearly wrong decision (holding an answer while spending its mana)
and changes nothing else measured.
