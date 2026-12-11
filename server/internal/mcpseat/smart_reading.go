package mcpseat

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// SmartPassReading is what smart auto-pass makes of one frame, for a
// harness outside this package: botarena's measurement of #4734 slice 8,
// which puts every priority window of an arena game through this rule.
// It is smartPassApplies and scanResponses, unchanged, so the measurement
// reads the same port that smart_test.go holds to the shared agreement
// fixture (and that client/src/lib/smartPassAgreement.test.ts holds the
// browser to). It keeps no copy of the rule.
type SmartPassReading struct {
	// Window is whether the rule decides this frame at all: the seat
	// holds priority (a pass is on offer) and owes nothing first, no
	// choice, declaration, mulligan, loop notice or queuing trigger
	// (passGuards). A frame that is not a window is neither a stop nor a
	// pass: the browser holds it for a reason no setting changes.
	Window bool
	// Pass is the verdict in a window: smart auto-pass passes for the
	// player. False in a window is a stop.
	Pass bool
	// Respond is whether any move counts as a response at the default
	// "Stop for" categories, and Matched whether any of those carries
	// answers_now true.
	Respond, Matched bool
}

// ReadSmartPass reads one frame for the seat `me` with its legal moves.
func ReadSmartPass(v *protocol.GameView, me string, moves []legal.Move) SmartPassReading {
	self, ok := passGuards(v, me, moves)
	if !ok || aiseat.PassIndex(moves) < 0 {
		return SmartPassReading{}
	}
	_, passes := smartPassApplies(v, me, moves)
	respond, matched := scanResponses(v, me, moves, v.Turn.ActiveSeat == self.Seat)
	return SmartPassReading{Window: true, Pass: passes, Respond: respond, Matched: matched}
}

// IsResponse reports whether one move counts as a response in this
// frame at the default "Stop for" categories, read the way
// smartPassApplies reads every move (moveIsResponse, with the "any
// player may activate" rows of ADR 0106 §1 left out).
func IsResponse(v *protocol.GameView, me string, m legal.Move) bool {
	self := mySeat(v, me)
	if self == nil {
		return false
	}
	respond, _ := scanResponses(v, me, []legal.Move{m}, v.Turn.ActiveSeat == self.Seat)
	return respond
}
