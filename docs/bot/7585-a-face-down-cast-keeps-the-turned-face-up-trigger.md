# A face-down cast keeps the turned-face-up trigger (#7585, S75)

A card cast face up never triggers its own "when this is turned face up"
(CR 708.8), but the face-up and the morph cast had one price, so the
cheaper, listed first, won: with three lands open, Ainok Survivalist went
face up for {1}{G} with Mind Stone and Wizard Class there for its trigger to
destroy. The server now lists on a face-down offer what that trigger could
target now (`turned_up_targets`, [protocol.md](../protocol.md)). With
`Config.FaceDownKeepsFlip` (`face_down_flip.go`), a face-down cast whose list
names only opponents' permanents is worth 0.3 more. That beats the face-up
cast of the same card and little else, so the turn plan still spends the
mana on something better. A list that names one of the bot's own permanents
earns nothing, because the trigger may be a pump, so Skinthinner beside the
bot's own nonblack creature prices as before. `BaselineConfig()` turns it
off, `heuristic-without:FaceDownKeepsFlip` in the arena.
[Measurement](../bot-measurements/7585-a-face-down-cast-keeps-its-flip.md).
