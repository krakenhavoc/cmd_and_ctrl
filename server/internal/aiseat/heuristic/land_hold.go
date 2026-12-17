package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// land_hold.go is #6787's Config.LandBeforeHold: the turn's land drop is
// played before a hold passes the last main phase.
//
// Several rules turn the bot's decision into a pass so that mana waits
// for the end step before its turn: flashToEndStep holds a flash
// creature (#6680), and the turn plan holds members it would rather cast
// at instant speed. The land drop was never that decision, so it was
// dropped with it. In the turn's last main phase that loses the land
// drop for the turn, since a land can't be played in the end step, and
// the land would have added mana for the very card being held. In the
// round-11 self-play scan all eight such windows in 240 games were holds:
// Ancient Stone Idol held six times on the mkc precon table with a
// Mountain, Tocasia's Dig Site or Hostile Desert in hand (H 13700 round
// 12: Mountain at +8.01), and a plan of High Fae Trickster and Faerie
// Mastermind at the end step with an Island in hand (D 13331 round 8).
//
// With the switch on, a pass in the turn's last main-phase window, the
// stack empty, plays instead the land drop priced highest by the general
// scoring, when that price clears the pass threshold. The hold is
// decided again in the next window, with the land's mana counted.

// landBeforeHold returns the land drop to play in place of the pass d.
func (p *Policy) landBeforeHold(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.LandBeforeHold || !st.leftover || !st.sorcerySpeed || d.Index < 0 || d.Index >= len(moves) ||
		moves[d.Index].Kind != legal.KindPass || len(st.generalVals) != len(moves) {
		return d, false
	}
	best, bestVal := -1, p.cfg.PassThreshold
	for i := range moves {
		if moves[i].Kind == legal.KindLand && st.generalVals[i] > bestVal {
			best, bestVal = i, st.generalVals[i]
		}
	}
	if best < 0 {
		return d, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("land drop before the hold (%s) (+%.2f)", d.Reason, bestVal)}, true
}
