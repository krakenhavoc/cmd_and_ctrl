package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// optional_loop.go — Config.StopOptionalLoops: the bot stops a loop of
// "you may" triggers that only it can stop.
//
// Ondu Spiritdancer reads "Whenever an enchantment you control enters,
// you may create a token that's a copy of it. Do this only once each
// turn." Under Secret Arcade ("Nonland permanents you control … are
// enchantments") Ondu is an enchantment itself, so the token copy of
// Ondu that its yes makes is an enchantment entering: the token's own
// ability triggers on its own entry, and the token is a new object with
// a fresh "once each turn". Its yes makes the next one, and so on. The
// precon table at seed 28507 (dsc-miracle-worker) made 58 Ondus in one
// declare-blockers step and ran out the arena's 30-minute wall at turn
// 21, every view slower than the last as the board grew.
//
// The rules have no stop for it. CR 104.4b: a loop that contains an
// optional action is not a draw, and CR 732.2a leaves its controller to
// say how many times it goes round. The engine's breaker (game/
// loop_breaker.go) cannot see this one either: its run is keyed by
// source and restarted at every player decision, and here every
// iteration is a new source and an answered prompt. So the controller
// has to stop, and for a bot seat that is the policy.
//
// The policy counts its own yes answers to trigger prompts this turn by
// the prompt's words, which name the card and the ability and are the
// same for every token copy. Past optionalLoopCap it declines. The cap
// is the engine's DefaultLoopThreshold, chosen there to be unreachable by
// an ordinary turn: Mesa Enchantress's "you may draw" for every
// enchantment cast, or Nightmare Shepherd's copy for every death, does
// not come round twenty-five times in one turn outside a loop.

// optionalLoopCap is how many times in one turn the policy says yes to
// the same "you may" before it reads the prompt as a loop and declines.
// It matches game.DefaultLoopThreshold (heuristic may not import
// internal/game).
const optionalLoopCap = 25

// optionalStackCap is how many objects the stack may already hold when the
// policy is asked a "you may pay" of its own trigger before it reads the
// prompt as a loop and declines (#7049). Ulalek, Fused Atrocity copies
// every spell and ability its controller controls, copies included (CR
// 707.10), so with a copied cascade feeding it each payment doubles the
// stack: the m3c precon deal at seed 60000 paid fourteen times in one turn
// and built 30,000 copies, past any wall. A count of yeses like
// optionalLoopCap cannot stop a loop that doubles in time; the depth of
// the stack can. No turn outside a loop puts a hundred objects on it.
const optionalStackCap = 100

// mayPayOnDeepStack reports whether ch is a "you may pay" of the policy's
// own trigger asked while the stack already holds optionalStackCap
// objects. A tax an opponent's permanent levies, or an offer any player
// may take, is not the bot's loop to stop.
func (p *Policy) mayPayOnDeepStack(st *state, ch *protocol.PendingChoiceView) bool {
	if !p.cfg.StopOptionalLoops || ch == nil || ch.AnyPlayerOffer != nil || ch.Chooser != st.me {
		return false
	}
	if len(st.view.StackItems) < optionalStackCap {
		return false
	}
	controller, ok := st.controllerOfSource(ch.Source)
	return ok && controller == st.me
}

// mayKey names a trigger prompt by its words: the same for every object
// of a loop, where the source's instance ID is new each time.
func mayKey(ch *protocol.PendingChoiceView) string {
	if ch.Reason != "" {
		return ch.Reason
	}
	return ch.Source
}

// optionalLoopSpent reports whether the policy already said yes to this
// trigger prompt optionalLoopCap times this turn.
func (p *Policy) optionalLoopSpent(st *state, ch *protocol.PendingChoiceView) bool {
	if !p.cfg.StopOptionalLoops || ch == nil {
		return false
	}
	h := p.mayYesThisTurn
	if h == nil || h.seat != st.me || h.turn != st.turn {
		return false
	}
	key := mayKey(ch)
	n := h.counts[key]
	return n >= optionalLoopCap && !p.loopRunsOn(h, key, n, p.loopMarkOf(st.view, st.me))
}

// noteMayYes counts the decision when it says yes to a trigger prompt.
// A new turn forgets the last one's.
func (p *Policy) noteMayYes(st *state, moves []legal.Move, d aiseat.Decision) {
	if h := p.mayYesThisTurn; h != nil && (h.seat != st.me || h.turn != st.turn) {
		p.mayYesThisTurn = nil
	}
	if !p.cfg.StopOptionalLoops || d.Index < 0 || d.Index >= len(moves) || moves[d.Index].Kind != legal.KindChoice {
		return
	}
	cp := decode[choiceParams](moves[d.Index].Params)
	ch := st.choices[cp.ChoiceID]
	if ch == nil || ch.Kind != choiceTriggerPrompt || cp.Apply == nil || !*cp.Apply {
		return
	}
	if p.mayYesThisTurn == nil {
		p.mayYesThisTurn = &turnPickCounts{seat: st.me, turn: st.turn, counts: map[string]int{}}
	}
	p.mayYesThisTurn.counts[mayKey(ch)]++
	p.mayYesThisTurn.noteLoopMark(mayKey(ch), p.loopMarkOf(st.view, st.me))
}
