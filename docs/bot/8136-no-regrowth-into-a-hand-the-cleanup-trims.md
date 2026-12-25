# No regrowth into a hand the cleanup trims (#8136, S75)

Phyrexian Reclamation's return was priced at the card's worth in hand
whatever the hand held, so the mkc-revenant-recon seat paid {1}{B} and 2 life
with its last mana into a hand of seven, four turns running (seed 10200303,
rounds 7 to 10), and the cleanup discarded a card each time. With
`Config.ReturnReadsHandRoom` (`return_hand_room.go`), on the bot's own turn,
an activation that does nothing but return the bot's graveyard cards to its
hand ranks below the pass when the hand has no room for them through the
cleanup. The room is the maximum hand size less the cards held, the same
source's returns already on the stack and, before the draw step, the card it
draws, plus one play the bot can still make after paying: a land drop with a
land in hand, or a card the mana left casts. `BaselineConfig()` turns it off;
`heuristic-without:ReturnReadsHandRoom` seats today's heuristic without it.
[Measurement](../bot-measurements/8136-no-regrowth-into-a-full-hand.md).
