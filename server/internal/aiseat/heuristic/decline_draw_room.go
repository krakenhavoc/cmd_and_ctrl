package heuristic

// decline_draw_room.go is Config.DeclineDrawsReadRoom (#9181): the card a put's
// "if you don't, draw a card" draws is priced by the room in the bot's hand.
//
// Hakbal of the Surging Soul: "you may put a land card from your hand onto the
// battlefield. If you don't, draw a card." declineDrawsValue (puts.go) priced
// the draw as a whole card at any hand size. On lcc seed 9300202, turn 7, the
// bot held ten cards, four of them lands, with its land drop used: it drew,
// and discarded an Island and three Forests in the same turn's cleanup. Every
// other draw is discounted past the room in hand (draw_value.go).
//
// The room is the maximum hand size less the cards held, plus the plays still
// to come before the cleanup. drawRoom assumes one on the bot's own turn; the
// prompt comes in combat, with the mana often spent and the land drop made, so
// with a main phase still to come the play is counted only when the bot can
// make it (playLeftThisTurn, return_hand_room.go). On seed 9300201, turn 7, it
// held seven, drew, had nothing to play and discarded two Islands. A bot with
// no maximum hand size has room for every card.

// declinedCards is what n cards drawn by naming nothing on a put are worth, in
// whole cards: those past the room count drawOverflowShare each.
func (p *Policy) declinedCards(st *state, n float64) float64 {
	if !p.cfg.DeclineDrawsReadRoom || n <= 0 || st.seat == nil || st.seat.MaxHandSize < 0 {
		return n
	}
	room := st.drawRoom(nil)
	if st.myTurn && mainPhaseUpcoming(st.view) {
		room = float64(st.seat.MaxHandSize - st.seat.Hand.Count + st.playLeftThisTurn(st.myMana))
	}
	kept := min(max(room, 0), n)
	return kept + drawOverflowShare*(n-kept)
}
