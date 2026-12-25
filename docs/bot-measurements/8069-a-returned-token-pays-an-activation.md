# A returned token pays an activation's cost (#8069, S75)

**Change.** `Config.ActivationReturnsTokenCost` (`activation_return_cost.go`,
one line in `moves.go`'s activation pricing; off =
`heuristic-without:ActivationReturnsTokenCost`, and off in `BaselineConfig`).
An activated ability's return-a-permanent cost (`activateParams.ReturnIDs`)
is charged the whole value of each token it returns (`selfReturnCost`, as a
cast's return cost has been since #5247). A token put into a hand ceases to
exist (CR 111.7). A returned card is left free: whether a land back in hand
costs anything turns on the land drops left. Ninjutsu prices its own return
(`ninjutsu.go`) and never reaches the new line.

**The window.** judged71's `T2-04` (`judged-04f858b8-954-s1`; seed 7171204,
round 6, m3c-tricky-terrain). Wonderscape Sage's seven "(returning X)"
variants all priced +0.60, and the bot returned the Forest Dryad token. With
the switch, the token's variant prices −1.60 and the bot returns a tapped
Island. `TestActivationReturnsToken8069` holds the position to the switch
both ways, and `TestActivationReturnCostChargesTokensOnly` holds the helper.

**Measured** on develop `99ec60b66` (roll-up 80) against the branch, with the
`work/s82-cards` dump (35 `reversible_card` printings flattened):

| run | develop | branch |
|---|---|---|
| `boteval strength --seeds 4` (curated) | 16 / 24, 66.7% (46.7–82.0), Elo +120, pairs 5 / 1 / 6 split, 0 stalls | identical: all 24 games the same winner on the same turn |
| strength suite | 2593 / 2810 (pin 847) | 2597 / 2814 (pin 849): the 4 new judged71 positions, no new miss |
| judged71's T2 table replayed, 8 games, seeds 7171200–207 | — | 7 of 8 identical; 7171204 changes |

In 7171204 the fixed window is the one that changes. The Sage returns an
Island, not the token, and it is still activated 7 more times in that game,
each time returning a land card. The game then goes another way: on
develop m3c-tricky-terrain won on round 13, and on the branch
otc-grand-larceny wins on round 16. One game with a different winner is
noise, not a measured loss.

**What the games can't show.** Return-a-land activations that offer a token
are rare: 1 of 6 Wonderscape Sage activations in judged71's 24 games. No
head-to-head can separate the switch from noise at that rate. It is kept
because it removes a clearly wrong decision with no regression in games or
the suite.
