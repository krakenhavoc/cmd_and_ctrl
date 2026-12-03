package game

import "github.com/google/uuid"

// random_color.go — "choose a random color" (Gem Bazaar, S82 gap7 f090).
//
// The colour is one of W, U, B, R, G drawn from the keyed pick stream (ADR
// 0054), so a restore and an undo replay the same draw, and it is stored where
// a chosen colour is kept (Card.ChosenColor): per instance, in the snapshot,
// cleared when the permanent leaves the battlefield, shown as the same chip.
// Nothing is a player's choice, so nothing is asked.

// randomColors is the draw's population, in WUBRG order.
var randomColors = []string{"W", "U", "B", "R", "G"}

// ChooseRandomColorForEffect stores a random colour on the battlefield
// permanent source, on behalf of player, and returns it. A source that is not
// on the battlefield chooses nothing and the result is "". Caller must hold
// g.mu in write mode.
func (g *Game) ChooseRandomColorForEffect(player, source uuid.UUID) string {
	i := findCardOnBattlefield(g, source)
	if i < 0 {
		return ""
	}
	r := g.randForLocked(rngStream{kind: rngStreamPick, player: player, source: source})
	color := randomColors[r.IntN(len(randomColors))]
	g.Battlefield.Cards[i].ChosenColor = color
	g.layerVersion.Add(1)
	return color
}
