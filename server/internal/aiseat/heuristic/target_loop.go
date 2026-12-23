package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// target_loop.go — Config.StopTargetLoops: the bot stops a loop of its
// own that runs through a target pick, not a "you may".
//
// Venser, Fervent Forger reads "When Venser enters, choose one — … •
// Create two tokens that are copies of target permanent an opponent
// controls." A bot that copies an opponent's Venser (Stolen Identity off
// Xorn, Sakashima the Impostor) gets a Venser token whose own enter
// trigger offers that same opponent's Venser again. Each pick of it makes
// two more Venser tokens, so two more triggers; the legend rule keeps one
// of each pair and the board does not grow, but the turn never ends. On
// data42's cube deal 1042215 (ta11c-06-ur against ta11c-02-br's Venser)
// both seatings ran out the 10-minute wall on turns 7 and 8, the pin in
// seating A and today's bot in seating B (624 Venser picks in one combat
// damage step). #7025's spread sends the second trigger of each pair to
// a land, but the first keeps the loop alive.
//
// The trigger is not optional, so StopOptionalLoops' count of "yes"
// answers never sees it: what repeats is the pick. CR 732.2a leaves
// stopping a loop that holds a choice to the player who makes it, and
// the engine's breaker (game/loop_breaker.go) restarts at every
// decision. So the policy counts its own picks of each target this turn
// by the prompt's words (the same for every token's trigger, where the
// source is new each time) and the target's ID (the same opposing
// Venser). Past optionalLoopCap a pick of that target is priced below
// every other, and a target that makes no new trigger (a land, another
// creature) ends the loop. Twenty-five picks of one target by one prompt
// in a turn does not happen outside a loop.

// loopPickPrice is what a pick past the cap is worth: below any other
// pick the prompt offers, so another target is taken when there is one.
const loopPickPrice = -100

// loopPickKey names one target of one prompt, by the prompt's words.
func loopPickKey(ch *protocol.PendingChoiceView, target string) string {
	return mayKey(ch) + ">" + target
}

// targetLoopSpent reports whether the policy already picked one of
// targets for this prompt optionalLoopCap times this turn.
func (p *Policy) targetLoopSpent(st *state, ch *protocol.PendingChoiceView, targets []targetRef) bool {
	if !p.cfg.StopTargetLoops || ch == nil || ch.Chooser != st.me {
		return false
	}
	h := p.loopPicksThisTurn
	if h == nil || h.seat != st.me || h.turn != st.turn {
		return false
	}
	for _, t := range targets {
		if h.counts[loopPickKey(ch, t.ID)] >= optionalLoopCap {
			return true
		}
	}
	return false
}

// noteLoopPick counts the decision's targets when it answers a
// pick_target of the bot's own. A new turn forgets the last one's.
func (p *Policy) noteLoopPick(st *state, moves []legal.Move, d aiseat.Decision) {
	if h := p.loopPicksThisTurn; h != nil && (h.seat != st.me || h.turn != st.turn) {
		p.loopPicksThisTurn = nil
	}
	if !p.cfg.StopTargetLoops || d.Index < 0 || d.Index >= len(moves) || moves[d.Index].Kind != legal.KindChoice {
		return
	}
	cp := decode[choiceParams](moves[d.Index].Params)
	ch := st.choices[cp.ChoiceID]
	if ch == nil || ch.Kind != choicePickTarget || ch.Chooser != st.me {
		return
	}
	targets := cp.Targets
	if cp.Target != nil {
		targets = append(append([]targetRef(nil), targets...), *cp.Target)
	}
	if len(targets) == 0 {
		return
	}
	if p.loopPicksThisTurn == nil {
		p.loopPicksThisTurn = &turnPickCounts{seat: st.me, turn: st.turn, counts: map[string]int{}}
	}
	for _, t := range targets {
		p.loopPicksThisTurn.counts[loopPickKey(ch, t.ID)]++
	}
}
