package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// signature_tax_reach.go is Config.SignatureTaxPricesOut (#9481): a
// reactive signature spell is kept when its cast would price the next
// one off the bot's mana.
//
// DROPPED, reference only (#9481): it doesn't fire where the issue's
// casts were made. Replaying seeds 26600100–26600111 with it on and off
// played every game identically: seed 26600108 turn 11's third cast went
// at Ichor Wellspring on eight lands, where the next cast, {6}{U}{U}, was
// still payable. Head to head on two Tezzeret tables it was 48 / 96
// (40.2–59.8%), every deal split, 1 of 48 deals played differently.
//
// At an Oathbreaker table (ADR 0249) the signature spell goes back to
// the command zone each time it resolves, and each cast from there costs
// {2} more than the last (CR 903.8, rule 906.11). The keep rules
// (keepsCounter, counter_threat.go; keepsAnswer, keep_answers.go) price
// a cast as one card spent, as for a Counterspell in hand. In 24
// four-seat Oathbreaker games on develop a third and fourth cast went at
// an Ichor Wellspring and a Coruscation Mage (seed 26600108 turns 11 and
// 14), each priced one point over its target whatever the tally.
//
// bot266's SignatureKeepsItsTax counted each {2} already paid as one
// more card (a linear bar). It lost 3 deals both ways and 0 the other
// way: by the third cast the bar held Swords to Plowshares off Sheoldred.
// The tax's real cost is not the tally. It is whether the next cast is
// still affordable. So here the cast counts one card more only when the
// next cast's cost (printed mana value plus the tax after this cast)
// is above the mana the bot's sources make plus one land drop: this
// cast is the last use before the board grows into the next. A cast
// that leaves the next one payable is priced as before, and the bar
// never grows past two cards, so a Sheoldred-class threat (well above
// twice the bar) is still answered.

// signatureReachCards is the extra card a cast of the bot's own
// signature spell from the command zone spends when its tax prices the
// next cast beyond the bot's mana (Config.SignatureTaxPricesOut), or 0.
func (p *Policy) signatureReachCards(st *state, card *protocol.CardView, from string) int {
	if !p.cfg.SignatureTaxPricesOut || from != "command" || card == nil || !card.IsSignatureSpell || card.Owner != st.me {
		return 0
	}
	next := manaValue(card.ManaCost, 0) + 2*(st.commanderCasts(card.InstanceID)+1)
	if next > st.manaSourcesTotal()+1 {
		return 1
	}
	return 0
}
