# The landfall payoff that spends the most goes first (#7995)

**Change.** `Config.LandfallPayoffMostSpend` (`landfall_first.go`'s
`mostSpendPayoff`). Several landfall payoffs may go before the land drop. With the
switch, the one whose first cast lets the turn spend the most (by
`LandfallPayoffBySpend`'s search, its own landfall mana counted) goes ahead of the
highest-priced one. It does so only when it spends strictly more. A tie, or a
payoff the search can't price, keeps the price order. Off is
`heuristic-without:LandfallPayoffMostSpend`.

**Why.** In bot75's sequencing audit (seed 7507304, turn 6, `jund-landfall`, develop
`c5efa0d51`) the bot had six lands and a Forest. It cast Bristly Bill (+4.92) and
Courser of Kruphix (+3.88) before the Forest, and Nissa, Resurgent Animist (+3.70)
stayed in hand with two lands idle. #7379's `LandfallPayoffBestCast` let Bill go
first without the spend check. With Nissa first, the Forest's Nissa mana pays for
Courser after Bill.

**Unit tests** (`landfall_most_spend_test.go`): the seed 7507304 shape casts the
landfall-mana payoff first, and the dearest one with the switch off. With mana for
all three, the choice is the same as with the switch off.

**Replay.** Seed 7507304 (`m3c-tricky-terrain, otc-desert-bloom, jund-landfall,
lcc-explorers-of-the-deep`, lockstep, 40 life). With the switch, turn 6 seat 2 casts
Nissa ("the turn spends 8 with it first, 6 with the dearer one"), then Bill, then
the Forest, then Courser with the Forest's Nissa mana. That's three spells, not
two. Without the switch it replays the game's Bill, Courser, Forest.

## Games

Lockstep, rotation, `GOMAXPROCS` 1–3, from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened.

| run | table | seeds | games | result |
|---|---|---|---:|---|
| head to head, `boteval strength --current heuristic --baseline heuristic-without:LandfallPayoffMostSpend`, turn budget 40 | `jund-landfall, m3c-tricky-terrain, jund-landfall, otc-desert-bloom` | 7598900–911 | 24 | 12 / 24 (50.0%, Wilson 31.4–68.6%), Elo +0; pairs: same policy won both 0, split 12; every game the same winner on the same turn as with the switch off |
| fire count, `boteval arena`, decision log `all`, turn budget 40, 40 life | the same four decks | 7598900–911 | 12 | 0 of 39 payoff-first decisions changed |

This is a rare decision. In the audit's 40 games, 11 turns had a landfall-mana
payoff that could be cast before the land and wasn't, and two of them lost a cast.
So the win rate can't show it. It's kept because it removes a clearly wrong order
(a castable spell left in hand with mana idle) and changes nothing else measured.

## Strength against the pin

`boteval strength --seeds 4` (curated tables, seeds 1000–1003, pin
`7f9090ce8b6f`): develop `5ee47ae5c` and this branch both win 16 / 24 (66.7%,
46.7–82.0%), Elo +120, pairs 5 / 1 / 6. All 24 games have the same winner on the
same turn. The suite is 2547 / 2775 on both, with 0 new misses (pin 832).
