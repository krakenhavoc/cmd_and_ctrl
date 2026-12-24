package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// graveyard_land_take.go is Config.GraveyardLandsByHand (#7625): a land
// taken from the bot's graveyard into its hand is priced as a card in that
// hand.
//
// valueTakenFromGraveyard prices every named card at cardValue, which reads
// a land by the bot's untapped mana. Tapped out in combat with 24 mana
// sources, a land drop already made and six lands among eight cards in
// hand, the bot paid 1.50 for a seventh and took it off Six's mill
// (judged-eb12c1ed-2233-s1). Config.LibraryPicksByHand fixed the same
// misreading for a library look.
//
// With the switch on such a land has libraryPickValue's price, which reads
// all the bot's sources and the lands it holds. When it would only be
// discarded again at this turn's cleanup (discardedAtCleanup) it is worth
// nothing in hand, less FuelFloor, what a land in the graveyard is worth to
// the bot: the pick is then declined where it may be. Nonlands and a pick
// that goes anywhere but the hand keep their price.

// graveyardLandTake is the correction to valueTakenFromGraveyard's price of
// one answer: for each land named, its price in this hand less the
// cardValue it was counted at. Zero with the switch off.
func (p *Policy) graveyardLandTake(st *state, ch *protocol.PendingChoiceView, named []string) float64 {
	if !p.cfg.GraveyardLandsByHand || !intoYourHand(ch) {
		return 0
	}
	var v float64
	for _, id := range named {
		c := st.graveyard[id]
		if c == nil || !isLand(c) {
			continue
		}
		worth := st.libraryPickValue(p.cfg, c)
		if st.discardedAtCleanup(p.cfg) {
			worth = -libraryTakeFloor - p.cfg.FuelFloor
		}
		v += worth - st.cardValue(p.cfg, c)
	}
	return v
}

// discardedAtCleanup reports whether one more land in the bot's hand would
// be discarded at the end of this turn: it is the bot's turn, its land drop
// is used, its hand is over the maximum size already, and lands are spare
// to it, so a land is what it discards.
func (st *state) discardedAtCleanup(cfg Config) bool {
	return st.myTurn && st.seat != nil && st.seat.MaxHandSize >= 0 &&
		st.seat.LandsPlayedThisTurn >= st.seat.LandDropsPerTurn &&
		len(st.seatHand()) > st.seat.MaxHandSize &&
		st.rampSpare(cfg, st.manaSources())
}
