package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// face_up_body.go is #8172's Config.PriceFaceUpBody (data89).
//
// valueOfTurnFaceUp priced turning a face-down permanent face up at the
// flat SpecialActionValue whatever it became: a cloaked Hellkite Tyrant
// and a disguised 2/2 that stays a 2/2 both read +1.00, under
// InstantThreshold in every window but the bot's own main phase. Seed
// 8989304's Tyrant was offered face up in 32 windows and turned up in
// round 11.
//
// The controller's own view now carries the card underneath
// (CardView.FaceUp, owner decision of 2026-12-25, CR 708.5). With the
// switch on, the flip is credited with what the creature becomes over
// the 2/2 it is now: Weights.CreatureValue of the face-up body less that
// of the face-down one, never below zero. The counters, anthems, tapped
// state and summoning sickness on the permanent carry over, since
// turning face up keeps the object (CR 708.8). A flip to a body no
// better than a 2/2 keeps its flat price, and so does a flip whose view
// carries no FaceUp (an older server, or a card that is not a
// creature face up).

// faceDownPower and faceDownToughness are the CR 708.2a body every
// face-down permanent has before effects. The view's power/toughness
// less these is what effects and counters add, which the face-up body
// keeps.
const (
	faceDownPower     = 2
	faceDownToughness = 2
)

// faceUpBodyValue is what turning c face up gains in creature value.
func (p *Policy) faceUpBodyValue(st *state, c *protocol.CardView) float64 {
	if !p.cfg.PriceFaceUpBody || c == nil || c.FaceUp == nil || !c.IsFaceDownPermanent() {
		return 0
	}
	up := faceUpBody(c)
	if !isCreature(up) {
		return 0
	}
	gain := st.w.CreatureValue(up) - st.w.CreatureValue(c)
	return max(0, gain)
}

// faceUpBody is c as it would be turned face up: the printed card under
// it, with the modifications the permanent already carries.
//
// #10386: only a face-down creature has CR 708.2a's 2/2 to take away. A
// face-down permanent whose body is listed instead, like Yedora, Grave
// Gardener's Forest land, keeps its own numbers (0/0 for a land), so its
// counters and pumps are all modification.
func faceUpBody(c *protocol.CardView) *protocol.CardView {
	fu := c.FaceUp
	up := *c
	up.FaceDown = false
	up.FaceDownKind = ""
	up.FaceUp = nil
	up.Name = fu.Name
	up.TypeLine = fu.TypeLine
	up.Colors = fu.Colors
	up.Abilities = fu.Abilities
	basePower, baseToughness := 0, 0
	if isCreature(c) {
		basePower, baseToughness = faceDownPower, faceDownToughness
	}
	up.Power = max(0, fu.Power+c.Power-basePower)
	up.Toughness = fu.Toughness + c.Toughness - baseToughness
	return &up
}
