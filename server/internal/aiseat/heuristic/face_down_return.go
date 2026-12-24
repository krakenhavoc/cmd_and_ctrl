package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// face_down_return.go is #7894's Config.RemovalNetsFaceDown: removal that
// hands its target's controller a face-down 2/2 (Reality Shift's manifest,
// Unwanted Remake's manifest dread; `returns.face_down`, #6724) is priced
// net of that 2/2, as Pongify's 3/3 Ape already is (net_removal.go).
//
// returnValue priced creature tokens, life and lands, never face_down, so
// Reality Shift was clean removal. judged60's `judged-9255e5cd-239-s2`
// (seed 8060105, round 2): the bot cast it at a 1/1 Pteramander for +3.42,
// trading a 1/1 for a 2/2 and its only cheap exile.

// faceDownReturnValue is what r's face-down creatures are worth to the
// controller of the removed permanent c: a vanilla 2/2 each (CR 701.40a,
// 708.2a). Zero with the switch off or with no face-down return.
func (p *Policy) faceDownReturnValue(st *state, c *protocol.CardView, r *protocol.TargetReturnView) float64 {
	if !p.cfg.RemovalNetsFaceDown || c == nil || r == nil || r.FaceDown <= 0 {
		return 0
	}
	body := protocol.CardView{Power: 2, Toughness: 2, FaceDown: true, Controller: c.Controller}
	return float64(r.FaceDown) * st.w.CreatureValue(&body)
}
