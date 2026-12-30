package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"

// once_offered.go — #7269 (data29): a cast the window offers once is
// not held.
//
// The hold rules in decideGeneral (hold_removal.go, keep_answers.go,
// eot_draws.go, flash_hold.go, ninja_hold.go, waitmain.go,
// cast_own_stack.go) set a cast aside on the premise that a later window
// offers it again: the card stays in the hand. A resolution_cast prompt
// breaks that premise. Suspend's last counter, discover, Finale of
// Promise, Arcane Bombardment and Diluvian Primordial offer the cast
// once, with no pass, and the decline the enumerator marks always legal
// is what the fallback took: Suspended Sentence stayed in exile at +9.58
// (data29, 395701 A, turn 5), and Path to Exile went to the hand from
// discover at +106.29 (395303 B, turn 6). An exile play that closes on
// pass is the same window with a pass on offer: holding it is passing it.

// castOfferedOnce reports whether m is a cast this window offers and no
// later one does: a move answering a resolution_cast prompt, a cast from
// the hand a spell on the stack takes away (wheel_on_stack.go, #10247),
// or a cast whose card's exile play for the bot closes on the next pass.
func (p *Policy) castOfferedOnce(st *state, m legal.Move) bool {
	if !p.cfg.OnceOfferedCastsSkipHolds || m.Kind != legal.KindCast {
		return false
	}
	if m.ResolutionCast != "" {
		return true
	}
	cp := decode[castParams](m.Params)
	if st.handGoneBeforeHold(m, cp) {
		// #10247 (wheel_on_stack.go): a spell on the stack takes the hand
		// the card would wait in.
		return true
	}
	card := st.castCard(cp)
	return card != nil && card.ExilePlay != nil && card.ExilePlay.ClosesOnPass && card.ExilePlay.Player == st.me
}
