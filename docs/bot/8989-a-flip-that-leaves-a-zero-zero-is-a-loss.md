# A face-up flip that leaves a 0/0 is a loss (#8989, S75)

#8172's `PriceFaceUpBody` credits a `turn_face_up` only with what the face-up
body gains over the 2/2, never below zero. So a flip to a worse body keeps the
flat `SpecialActionValue` (+1.00), and the worst body is one that dies. In
data131 (seed 13110401, turn 5) Zimone's landfall manifested a Walking
Ballista, and the bot turned the 2/2 up for X=0 at +1.00. Turning face up is
not entering the battlefield (CR 708.8), so no counters came with it, and CR
704.5f put the 0/0 into the graveyard.

With `Config.FaceUpDeathIsLoss` (`face_up_dies.go`), a flip whose face-up
creature would have toughness 0 or less loses the creature. The flat value and
the face-down body's `Weights.CreatureValue` come off its price. The toughness
is the one #8172's face-up body reads: the printed toughness plus the counters
and pumps the permanent already carries, and megamorph's +1/+1 counter (CR
702.37b) when that is the route. So a megamorphed 0/0 lives as a 1/1 and keeps
its price.

A printed `*` is the importer's 0 stand-in (`Card.VariableToughness`), not a
death. The controller's `CardView.face_up` now says so in
`variable_toughness` (`protocol/face_up_view.go`). That's an additive field,
sent to the controller only, like the rest of `face_up`. `BaselineConfig()`
turns the switch off, and `heuristic-without:FaceUpDeathIsLoss` does the same
in the arena.
