# The land on top of the library before the one in hand (#7989)

**Change.** `Config.LibraryTopLandFirst` (`land_library_top.go`). A land the bot
may play from the top of its library (Oracle of Mul Daya, Courser of Kruphix) is
priced 0.05 over the best land in its hand. This applies when every other land on
offer is in the hand and the hand land leads only by a tie-break (at most 0.80).
With one drop left, a hand land that enters untapped and buys a play the top land
doesn't still goes first. A land from exile keeps its place. Off is
`heuristic-without:LibraryTopLandFirst`.

**Why.** bot75's sequencing audit, 40 four-seat games on develop `c5efa0d51`. In 3
of the 5 windows where both were on offer, the bot played the hand land, so it was
one card down. Seed 7507301 turn 4: Blood Crypt tapped over Oracle's Swamp, with
no mana left to spend. Seed 7507301 turn 5: Swamp from the hand before Oracle's
Forest. Seed 7507401 turn 7: Woodland Cemetery over Courser's Sulfurous Springs.

**Unit tests** (`land_library_top_test.go`): the top land goes before an untapped
hand land and before an idle tapland, and both choices flip with the switch off. A
hand land that casts the turn's four-drop stays first with one drop left. The top
land goes first with two drops left. A land offered from exile leaves the top
land's price unchanged.

**Strength suite.** `judged-3abf705c-1863-s0` now passes. It is Oracle of Mul
Daya's Yavimaya Coast on top beside lands in hand, the same mistake, labelled in
#3615's judged rounds. Its known-miss file is removed. Today's heuristic passes
2504 / 2766 positions (develop 2503), with 0 new misses, and the pin passes 832.

## Games

Lockstep, rotation, `GOMAXPROCS` 1–3 (results don't depend on it, #7387), from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened.

| run | table | seeds | games | result |
|---|---|---|---:|---|
| head to head, `boteval strength --current heuristic --baseline heuristic-without:LibraryTopLandFirst`, turn budget 40 | `jund-landfall, m3c-tricky-terrain, jund-landfall, otc-desert-bloom` | 7598900–911 | 24 | 12 / 24 (50.0%, Wilson 31.4–68.6%), Elo +0; pairs: same policy won both 0, split 12 |
| fire count, `boteval arena`, decision log `all`, turn budget 40, 40 life | the same four decks | 7598900–911 | 12 | the rule moved the land drop in 2 windows (seed 7598910, turns 11 and 12) |

The rule decides a land drop that comes up about once in six games, and only
under Oracle or Courser, so the win rate can't show it. It is kept because it
removes a clearly wrong play (a card lost) with no regression.

## Strength against the pin

`boteval strength --seeds 4` (curated tables, seeds 1000–1003, pin
`7f9090ce8b6f`): develop `c5efa0d51` and this branch both win 16 / 24 (66.7%,
46.7–82.0%), Elo +120, pairs 5 / 1 / 6. All 24 games have the same winner on the
same turn. The curated tables have no Oracle or Courser.
