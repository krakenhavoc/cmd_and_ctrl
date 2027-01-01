package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"

// timing_lock_hold.go is Config.TimingLockSkipsHolds (#10268, judged151,
// judged162): a cast held for an opponent's turn is not held when an
// opponent's sorcery-timing lock shuts that window.
//
// Held removal (#6596, hold_removal.go) and the held flash card (#6680,
// flash_hold.go) wait for an instant-speed window on a later turn, and
// HoldUpMana (holdup.go) keeps their mana open in the bot's own main
// phase. Teferi, Time Raveler's static, "Each opponent can cast spells
// only any time they could cast a sorcery", takes every such window away
// (CR 307.1). The view stamps it on the card in every zone
// (`shuts_opponents_instants`, game.ShutsOpponentsInstantsOf), so:
//
//   - With an opponent's such spell on the stack, the bot's priority now
//     is its last instant-speed window. On seed 15151002 (table F10,
//     round 9, seq 1691–1694) mkc-deadly-disguise passed twice with
//     Path to Exile on offer, "hold for an opponent's turn" (+7.29),
//     Teferi resolved, and the seat died with Path in hand
//     (`judged-55ee2ad8-1694-s1`). The hold now lets go and the card is
//     weighed as a cast of this window, at its best pick.
//   - With an opponent's such permanent on the battlefield, the bot can
//     cast only in its own main phase with the stack empty. A hold there
//     waits for nothing. On seed 16250003 (judged162's F5 table, round
//     19, seq 3892 and 3900) otc-most-wanted on 1 life passed both main
//     phases with "hold up: 1 mana for Abrade (+14.19)" and Path to
//     Exile at Atraxa priced +28.38.
//
// A counterspell aimed at the Teferi spell is a cast of this window
// anyway; nothing here holds it back.

// instantWindowsShut reports whether an opponent's sorcery-timing lock is
// on the stack or the battlefield: no instant-speed window the bot's held
// casts wait for will come while it lasts.
func (p *Policy) instantWindowsShut(st *state) bool {
	if !p.cfg.TimingLockSkipsHolds || st.view == nil {
		return false
	}
	for i := range st.view.Stack.Cards {
		c := &st.view.Stack.Cards[i]
		if c.ShutsOpponentsInstants && st.isOpponent(c.Controller) {
			return true
		}
	}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.ShutsOpponentsInstants && st.isOpponent(c.Controller) {
			return true
		}
	}
	return false
}

// timingLockVoidsHold reports whether m is a cast whose hold for a later
// instant-speed window an opponent's sorcery-timing lock makes void.
func (p *Policy) timingLockVoidsHold(st *state, m legal.Move) bool {
	return m.Kind == legal.KindCast && p.instantWindowsShut(st)
}
