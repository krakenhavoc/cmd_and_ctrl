package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// searched_land_drop.go is #7632's Config.PriceSearchedLandDrop: a land spell
// that also puts a land into the hand supplies the turn's land drop when the
// bot has no land to play.
//
// Cultivate declares one land onto the battlefield and one card searched out
// to hand (`lands` 1, `tutors` 1). The second was priced as any tutored card.
// With no land in hand it is one more thing: played this turn, it is a mana
// source from now on, with its landfall. In judged-893461d7-647-s2 the bot
// had four mana, no land in hand and a six-drop, and cast a 3/3 (+3.25) over
// Cultivate (+2.60).
//
// With the switch on, in the bot's own main phase with a land drop left and
// no land to play, one such card is worth the mana source it becomes, the
// ramp premium for it after the lands the spell puts down, and the bot's
// landfall payoffs for it, less the card it takes out of the hand
// (Weights.Hand). Never below zero: the land need not be played. So a bot
// with its mana covered and no landfall payoff adds nothing.
//
// Which tutors find a land is not on the wire. A cast that declares both
// `lands` and `tutors` is a search for lands that splits them (Cultivate,
// Kodama's Reach, Nissa's Pilgrimage, Flare of Cultivation, Peregrination);
// Settle the Wilds, Bounty of Skemfar and Verdant Crescendo, whose second
// card is another kind, are read the same and priced too high by this much. A
// tutor alone (Sylvan Scrying) can't be told from Demonic Tutor, so it keeps
// its old price. Two such spells in one turn plan each count the land drop,
// which only one of them fills.

// searchedLandDropValue is what the land a cast of card puts into the hand
// adds as this turn's land drop.
func (p *Policy) searchedLandDropValue(st *state, card *protocol.CardView, ps purposeSet) float64 {
	if !p.cfg.PriceSearchedLandDrop || !p.cfg.PricePurposes || !st.sorcerySpeed || st.seat == nil ||
		ps.lands <= 0 || ps.tutors-ps.tutorsOntoBattlefield <= 0 || ps.landsFromHand > 0 ||
		st.seat.LandsPlayedThisTurn >= st.seat.LandDropsPerTurn {
		return 0
	}
	if indexOfKind(st.landChoices, legal.KindLand) >= 0 {
		return 0
	}
	for i := range st.seat.Hand.Cards {
		if isLand(&st.seat.Hand.Cards[i]) {
			return 0
		}
	}
	v := st.w.ManaSource - st.w.Hand
	v += p.rampFor(st, card, ps.lands+1) - p.rampFor(st, card, ps.lands)
	v += p.landfallValue(st, 1)
	return max(v, 0)
}
