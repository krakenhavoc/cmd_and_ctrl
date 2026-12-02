package game

import (
	"strconv"

	"github.com/google/uuid"
)

// face_up_pay_life.go — S82 (gap d030): a morph cost that is life.
//
// "Morph—Pay 5 life" (Zombie Cutthroat). CR 702.37e: to turn the permanent face
// up, show what its morph cost would be, pay that cost, then turn it face up.
// Here the cost is paying life (CR 119.4): only from a life total at least as
// large as the payment, and not at all while the player's life total can't
// change or their life can't be lost (CR 119.8). Turning a permanent face up is
// a special action, neither casting a spell nor activating an ability, so "can't
// pay life to cast spells or activate abilities" does not reach it.
//
// The declaration carries the amount (FaceDownCast.FaceUpPayLife), the offer
// copies it (SpecialAction.PayLife) and is made only while the controller can
// pay it, so the enumerator, the view and the engine agree; nothing is named on
// the payload, since there is nothing to pick.

// turnFaceUpPayLifeLabel is the menu row and the log line for a life cost.
func turnFaceUpPayLifeLabel(n int) string {
	return "Turn face up — pay " + strconv.Itoa(n) + " life"
}

// faceUpPayLifePayableLocked reports whether `actor` could pay this offer's
// life cost right now. True for every offer with none.
//
// Caller must hold g.mu (read or write).
func (g *Game) faceUpPayLifePayableLocked(actor uuid.UUID, sa SpecialAction) bool {
	if sa.PayLife <= 0 {
		return true
	}
	return g.CanPayLifeLocked(g.playerByIDLocked(actor), sa.PayLife)
}

// payFaceUpLifeLocked pays the offer's life cost (CR 119.4). A no-op for an
// offer with none. Checked beforehand by faceUpPayLifePayableLocked.
//
// Caller must hold g.mu in write mode.
func (g *Game) payFaceUpLifeLocked(p *Player, source uuid.UUID, sa SpecialAction) error {
	if sa.PayLife <= 0 {
		return nil
	}
	return g.payLifeAsCostLocked(source, p.ID, sa.PayLife)
}
