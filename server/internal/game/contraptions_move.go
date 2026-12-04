package game

import (
	"github.com/google/uuid"
)

// contraptions_move.go — the two Contraption actions that move something
// that already exists: reassembling a Contraption onto another sprocket
// (Cogmentor) and moving the crank counter on demand (Clock of
// DOOOOOOOOOOOOM!). Like the rest of the Contraptions they are outside the
// Comprehensive Rules (CR 701.45a); the cards' own reminder text is the
// rule ("Reassemble target Contraption you control. (Move it onto another
// one of your sprockets.)"). See contraptions.go.

// crankMoveChosen is the crank's answer for a card's own move of the crank
// counter. An on-disk key. Reassembling (Cogmentor) is in
// contraptions_reassemble.go.
var crankMoveChosen = RegisterChooseCardsThen("contraption/crank-move", crankChosenFn)

// CrankNextSprocketForEffect is "move the CRANK! counter to your
// Contraption deck's next sprocket and crank any number of that
// sprocket's Contraptions" (Clock of DOOOOOOOOOOOOM!): the same move and
// the same optional crank as the turn-based action of the precombat main
// phase, at the player's own say-so. Source is the card doing it.
//
// Caller must hold g.mu.
func (g *Game) CrankNextSprocketForEffect(player, source uuid.UUID) error {
	p := g.playerByIDLocked(player)
	if p == nil || p.Eliminated {
		return nil
	}
	g.crankNextSprocketLocked(p, source, crankMoveChosen)
	return nil
}
