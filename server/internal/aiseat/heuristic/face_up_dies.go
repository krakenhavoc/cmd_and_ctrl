package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// face_up_dies.go is #8989's Config.FaceUpDeathIsLoss (data131).
//
// #8172's faceUpBodyValue credits a flip only with what it gains, never
// below zero, so a flip to a worse body keeps the flat +1.00. The worst
// body is one that dies. In seed 13110401 Zimone's landfall manifested
// a Walking Ballista, a 2/2 face down, and the bot turned it up for X=0
// at +1.00. Turning face up is not entering the battlefield (CR 708.8),
// so no counters came with it, and CR 704.5f put the 0/0 into the
// graveyard at once.
//
// With the switch on, a flip whose face-up creature would have
// toughness 0 or less loses the creature: the flat value and the
// face-down body's CreatureValue come off its price. The toughness is
// faceUpBody's (the printed one plus the counters and pumps the
// permanent already carries), with megamorph's +1/+1 counter (CR
// 702.37b) when that is the route. A `*` toughness
// (FaceUpView.VariableToughness) is the importer's 0 stand-in and is
// not read as a death.

// faceUpDies reports whether turning c face up leaves a creature with
// toughness 0 or less.
func (p *Policy) faceUpDies(c *protocol.CardView, megamorph bool) bool {
	if !p.cfg.FaceUpDeathIsLoss || c == nil || c.FaceUp == nil || !c.IsFaceDownPermanent() || c.FaceUp.VariableToughness {
		return false
	}
	up := faceUpBody(c)
	if !isCreature(up) {
		return false
	}
	t := up.Toughness
	if megamorph {
		t++
	}
	return t <= 0
}
