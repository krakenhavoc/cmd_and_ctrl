# A face-down permanent is turned up for what it becomes (#8172, S75)

The `turn_face_up` special action was priced at the flat
`SpecialActionValue` (+1.00) plus what the card declares in `Purpose.FaceUp`,
whatever the permanent turned into. A cloaked Hellkite Tyrant and a disguised
2/2 that stays a 2/2 both read +1.00, under `InstantThreshold` in every window
but the bot's own main phase. In data89 (seed 8989304) a cloaked Tyrant was
offered face up in 32 windows from round 6 and turned up in round 11. The bot
could not do better: its view of its own face-down permanent carried the art
and the cost, not the card.

The owner decided on 2026-12-25 that the controller's own view carries the
card underneath, as a human sees when they peek at their own morph (CR 708.5):
`CardView.face_up` (`protocol/face_up_view.go`), sent to the controller and to
nobody else ([docs/protocol.md](../protocol.md)).

With `Config.PriceFaceUpBody` (`face_up_body.go`) the flip is credited with
`Weights.CreatureValue` of the face-up body less that of the face-down one,
never below zero. The face-up body keeps what the permanent already has:
counters, an anthem's pump (the view's P/T less the 2/2), tapped state and
summoning sickness, since turning face up keeps the object (CR 708.8). A flip
to a body no better than a 2/2, to a card that is no creature, or on a view
with no `face_up` keeps its flat price. `BaselineConfig()` turns it off, and
`heuristic-without:PriceFaceUpBody` does the same in the arena.
[Measurement](../bot-measurements/8172-a-face-down-permanent-is-turned-up.md).
