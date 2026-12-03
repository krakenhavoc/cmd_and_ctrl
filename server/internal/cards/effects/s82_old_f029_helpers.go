package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f029_helpers.go — helpers for gap7 batch f029 (#6479).

// ShuffleIntoOwnersLibraryInsteadOfDying is "If this creature would die,
// shuffle it into your library instead" (Saiba Syphoner): the Darksteel
// Colossus replacement narrowed to a move from the battlefield to the
// graveyard (CR 700.4), so a discard or a mill is left alone. A card goes
// only to its owner's library (CR 400.3).
func ShuffleIntoOwnersLibraryInsteadOfDying(label, rowLabel string) game.ReplacementEffect {
	r := ShuffleIntoOwnersLibraryInstead(label)
	inner := r.AppliesTo
	r.AppliesTo = func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
		return ev.OldZone == game.ZoneBattlefield && inner(ev, g, src)
	}
	r.RowLabel = rowLabel
	return r
}
