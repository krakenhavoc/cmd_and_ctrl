package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// one_draw_win.go is Config.OneDrawFromLoop (#8587, #8474 piece 2, ADR
// 0247 amendment 5): an opponent one piece from a drain loop is priced by
// the chance it completes the loop by its next turn, from public
// information only.
//
// #8011 (drain_loop.go) prices an assembled loop: Sanguine Bond (or Vito)
// beside Exquisite Blood (or Bloodthirsty Conqueror) on one seat wins the
// moment anyone else loses life. A seat holding only one half read as an
// enchantment of no special worth, even when the bot had seen the other
// half in that seat's hand.
//
// The estimate (oneDrawLoopChance) reads only what the seat's view shows:
//
//   - a missing half in the seat's hand that the bot has seen (KnownByYou:
//     a reveal, a Ninja's hit) is counterKnownShare;
//   - otherwise a seat that cannot cast black cards (its visible
//     commanders have no black, as mayCastBlue reads blue) is 0: every
//     declared half is black;
//   - otherwise oneDrawLoopDeckShare, the chance a Commander deck that
//     runs one half runs the other, halved for each missing half the seat
//     has already lost to its graveyard or exile (decks are singleton),
//     times the share of its unseen cards it holds or draws by its next
//     turn: (unseen hand + 1) / (unseen hand + library).
//
// A card in an opponent's hand that the bot has not seen, and every card
// of its library, never reach the estimate, whatever the view carries
// (one_draw_win_internal_test.go). The price is LethalClockFloor times
// min(1, chance / OneDrawWinShare), so a known half in hand prices the
// lone half at the lethal-threat level, and an unseen one at a few
// percent of it: from public information a named card is about one draw
// in the library's size.

// oneDrawWinShare is Config.OneDrawWinShare's default.
const oneDrawWinShare = 0.5

// oneDrawLoopDeckShare is the chance a deck that runs one half of the
// drain loop runs at least one card of the other half.
const oneDrawLoopDeckShare = 0.5

// oneDrawLoopSeenLoss is what each missing half the seat has lost to its
// graveyard or exile leaves of oneDrawLoopDeckShare.
const oneDrawLoopSeenLoss = 0.5

// isLoopHalf reports whether c declares the half named by drain.
func isLoopHalf(c *protocol.CardView, drain bool) bool {
	d, g := drainLoopHalves(c)
	if drain {
		return d
	}
	return g
}

// oneDrawLoopChance is the chance opposing seat, which lacks the drain
// half when drain is set and the gain half otherwise, holds or draws it
// by its next turn, from public information only.
func (st *state) oneDrawLoopChance(seat string, drain bool) float64 {
	o := st.evals[seat]
	if o == nil || o.Eliminated || seat == st.me {
		return 0
	}
	var pv *protocol.PlayerView
	for i := range st.view.Seats {
		if st.view.Seats[i].ID == seat {
			pv = &st.view.Seats[i]
		}
	}
	if pv == nil {
		return 0
	}
	knownInHand := 0
	for i := range pv.Hand.Cards {
		c := &pv.Hand.Cards[i]
		if !c.KnownByYou {
			continue
		}
		if isLoopHalf(c, drain) {
			return counterKnownShare
		}
		knownInHand++
	}
	top := st.oneDrawKnownTop(pv)
	if top != nil && isLoopHalf(top, drain) {
		// #9263: its next draw is public, and it is the missing half.
		return counterKnownShare
	}
	if !st.mayCastColor(seat, "B") {
		return 0
	}
	share := oneDrawLoopDeckShare
	lost := func(cards []protocol.CardView, owned bool) {
		for i := range cards {
			c := &cards[i]
			if (!owned || c.Owner == seat) && isLoopHalf(c, drain) {
				share *= oneDrawLoopSeenLoss
			}
		}
	}
	lost(pv.Graveyard.Cards, false)
	lost(st.view.Exile.Cards, true)
	unseen := max(o.Hand-knownInHand, 0)
	pool := unseen + max(o.Library, 0)
	draws := unseen + 1
	if top != nil {
		// #9263: the next draw is known and is not the half, so only
		// the unseen hand can hold it, out of the cards not yet seen.
		pool--
		draws = unseen
	}
	if pool <= 0 {
		return 0
	}
	return share * min(1, float64(draws)/float64(pool))
}

// oneDrawLoopFloor is the least removal of opposing permanent c, or a
// counter at it as a spell when entering, is worth because its controller
// is one piece from a drain loop: 0 when the switch is off, c is no half,
// or its controller holds both halves or (as a permanent) another of c's.
func (st *state) oneDrawLoopFloor(cfg Config, c *protocol.CardView, controller string, entering bool) float64 {
	if !cfg.OneDrawFromLoop || !cfg.DrainLoopLethal || c == nil || controller == "" || controller == st.me || st.view == nil {
		return 0
	}
	d, g := drainLoopHalves(c)
	if d == g {
		// No half, or a card that is both: it is a loop on its own,
		// which drain_loop.go does not read either.
		return 0
	}
	drains, gains := st.drainLoopCounts()
	mine, other := drains[controller], gains[controller]
	if g {
		mine, other = other, mine
	}
	if other > 0 {
		// The loop is assembled (drainLoopPiece) or this spell completes
		// it (drainLoopCompletes): those price it already.
		return 0
	}
	if entering && mine > 0 || !entering && mine != 1 {
		// Another of the same half stays behind.
		return 0
	}
	chance := st.oneDrawLoopChance(controller, !d)
	if chance <= 0 {
		return 0
	}
	share := cfg.OneDrawWinShare
	if share <= 0 {
		share = oneDrawWinShare
	}
	return min(1, chance/share) * cfg.LethalClockFloor
}
