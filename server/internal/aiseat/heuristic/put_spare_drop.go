package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// put_spare_drop.go is Config.DeclinePutForSpareDrop (#7656): a land the
// turn's own land drop still plays gains nothing from a put whose "no"
// draws a card.
//
// Hakbal of the Surging Soul's "you may put a land card from your hand
// onto the battlefield. If you don't, draw a card" was priced as a mana
// source the bot spent no land drop on (putGain). That is right once the
// drop is used, or with more lands in hand than drops. In
// judged-94ad605c-984-s3 the bot attacked with its land drop unused and
// one Forest in hand: it put the Forest (4.06 against 3.70), where the
// card and then the Forest as the turn's drop gets the same land and a
// card more.
//
// Only a prompt that declares what declining draws (decline_draws) reads
// it. A put with nothing to gain by declining is still taken: the drop it
// saves may play a land drawn later.

// dropPlaysPut reports whether the bot plays the lands of its hand anyway
// this turn, so a put of one adds nothing over declining ch: its own turn
// with a main phase now or to come, and a land drop left for each land.
func (p *Policy) dropPlaysPut(st *state, ch *protocol.PendingChoiceView) bool {
	if !p.cfg.DeclinePutForSpareDrop || !p.cfg.PriceDeclineDraws || ch.DeclineDraws <= 0 || !st.myTurn || st.seat == nil {
		return false
	}
	if st.step != "precombat_main" && st.step != "postcombat_main" && !mainPhaseUpcoming(st.view) {
		return false
	}
	lands := 0
	hand := st.seatHand()
	for i := range hand {
		if isLand(&hand[i]) {
			lands++
		}
	}
	return lands <= st.seat.LandDropsPerTurn-st.seat.LandsPlayedThisTurn
}
