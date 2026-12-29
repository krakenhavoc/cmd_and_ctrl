package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// cleanup_release.go is #6969's Config.ReleaseBeforeCleanup: in the
// bot's own end step, a held instant the cleanup would discard to hand
// size is cast instead.
//
// holdsRemoval (#6596) and holdsFlash (#6680) keep an instant for an
// opponent's turn in every window of the bot's own turn. In its own end
// step that turn never comes for a card the cleanup throws away: round
// 12's judged games (#3615) held Infernal Grasp at Goldspan Dragon
// (+9.08) through the end step of game 37ca7ab7, turn 23, and then
// discarded it, the cheapest card by #6592's order; Go for the Throat,
// Path to Exile and Pongify went the same way in six more games.
//
// So with more cards in hand than the maximum hand size (CR 514.1), in
// the bot's own end step with an empty stack, a cast of a card that is
// among the ones the discard would take (cleanupPrice, the order
// the cleanup's discard uses) is not held, and it needs only
// LeftoverThreshold: the card is spent either way. A draw instant is not
// released: it puts as many cards back in hand as it takes out.

// discardedAtCleanup reports whether m casts a card from hand that the
// bot's coming cleanup discard to hand size would throw away.
func (p *Policy) discardedAtCleanup(st *state, m legal.Move) bool {
	if !p.cfg.ReleaseBeforeCleanup || m.Kind != legal.KindCast || !st.myTurn || st.step != "end" ||
		len(st.view.StackItems) > 0 || len(st.view.Stack.Cards) > 0 || st.seat == nil || st.seat.MaxHandSize < 0 {
		return false
	}
	return p.cleanupDiscards(st, m)
}

// cleanupDiscards reports whether m casts a card from hand that the
// cleanup's discard to hand size, as the hand stands, would take.
func (p *Policy) cleanupDiscards(st *state, m legal.Move) bool {
	return p.cleanupDiscardsWithout(st, m, "")
}

// cleanupDiscardsWithout is cleanupDiscards with the card gone, if it is
// in hand, gone from it first (cleanup_held_mana.go: the cast that would
// spend the mana).
func (p *Policy) cleanupDiscardsWithout(st *state, m legal.Move, gone string) bool {
	if m.Kind != legal.KindCast || st.seat == nil || st.seat.MaxHandSize < 0 {
		return false
	}
	goneAt := -1
	for i := range st.seat.Hand.Cards {
		if gone != "" && st.seat.Hand.Cards[i].InstanceID == gone {
			goneAt = i
		}
	}
	over := len(st.seat.Hand.Cards) - st.seat.MaxHandSize
	if goneAt >= 0 {
		over--
	}
	if over <= 0 {
		return false
	}
	cp := decode[castParams](m.Params)
	card := st.mine[cp.InstanceID]
	if card == nil {
		return false
	}
	at := -1
	for i := range st.seat.Hand.Cards {
		if st.seat.Hand.Cards[i].InstanceID == card.InstanceID {
			at = i
			break
		}
	}
	if at < 0 {
		return false
	}
	// The discard offers the cheapest cards first, and its sort is
	// stable (legal.DiscardOrder): at an equal price the card earlier in
	// hand goes first. The tie is broken by hand position, never by an
	// ID's value: IDs are fresh UUIDs in every game, so a tie broken on
	// them made one lockstep deal two different games (#7387).
	keep := p.cleanupPriceOnce(st, card.InstanceID)
	below := 0
	for i := range st.seat.Hand.Cards {
		if i == at || i == goneAt {
			continue
		}
		if k := p.cleanupPriceOnce(st, st.seat.Hand.Cards[i].InstanceID); k < keep || (k == keep && i < at) {
			below++
		}
	}
	return below < over
}
