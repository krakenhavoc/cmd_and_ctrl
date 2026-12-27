# A tutor to hand prices a land by what it unlocks in the hand (#9126, S75)

**Change.** `TutorLandUnlocksHand` (`tutor_land_unlock.go`), on in `DefaultConfig()`,
off in `BaselineConfig()` and with `heuristic-without:TutorLandUnlocksHand`. A tutor
to hand or top prices a land it offers at least at `landKeepValue` with the land put
in the hand: each held spell's keep value with the land as one more drop, less its
value without. That is the price a land in hand already keeps against a discard.
Before, a land was a flat `ManaSource*1.5` plus colour fit (about 1.6) whatever the
hand was waiting for. A spare land (`rampSpare`) keeps the old price.

**The miss.** Demonic Tutor on turn 5, two Swamps, no land in hand, holding a three-,
a five- and a six-drop: a castable 2/2 (2.91) beat the Swamp (1.61). With the switch
the Swamp is 3.86. On one land it is 2.32 against 1.75. On three lands, a castable
hand, two lands in hand, or seven sources, the pick is unchanged
(`tutor_land_unlock_test.go`).

**Games.** Develop `c0f503768` plus this change, the change in two chairs against
`heuristic-without:TutorLandUnlocksHand` in the other two, then the chairs swapped on
the same seeds. Lockstep, block grace 0, turn budget 40, cards from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened. No stalls.
Wilson 95% intervals.

| table | seeds | games | current wins | pairs (current / other / split) |
|---|---|---|---|---|
| mono-black-aristocrats, esper-control, golgari-reanimator, mono-green-stompy | 91260000–011 | 24 | 12 / 24, 50.0% (31.4–68.6) | 0 / 0 / 12 |
| mono-black-aristocrats, esper-control, orzhov-aristocrats, simic-ramp | 91261000–011 | 24 | 12 / 24, 50.0% (31.4–68.6) | 0 / 0 / 12 |
| mono-black-aristocrats ×4 (Demonic and Diabolic Tutor in every chair) | 91262000–011 | 24 | 12 / 24, 50.0% (31.4–68.6) | 0 / 0 / 12 |

Every deal played the same game in both seatings: same winning chair, same turn. The
switch changed no decision in these 72 games. Replaying the 256 library-pick windows
logged in 32 more all-heuristic games (seeds 25500000–009, 25510000–009,
25520000–011) with the switch on and off also changes none: no tutor resolved while
the bot was short of lands with a stuck hand.

**Strength.** `boteval strength --tables curated --seeds 4` against the pin
`7f9090ce8b6f`: 14 / 24, 58.3% (38.8–75.5%), Elo +58, pairs 3 / 1 / 8, the same 24
games as develop. Suite 2768 of 2959 on both, 0 new misses.

**What the games can't show.** A mana-screwed tutor is rare in these decks, so the
games rule out a regression and nothing more. The switch is kept because it removes a
clearly wrong pick, shown by the unit tests.
