package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// signature_tax_keep.go is Config.SignatureKeepsItsTax: a reactive
// signature spell is kept for a threat by the tax it has built up.
//
// DROPPED, reference only (#9481): head to head it won 45 of 96 games,
// 46.9% (37.2–56.8%), with pairs 0 / 3 / 45, and by the third cast the
// linear bar held Swords to Plowshares off Sheoldred, the Apocalypse.
//
// At an Oathbreaker table (ADR 0249) the signature spell goes back to
// the command zone every time it resolves, and each cast from there
// costs {2} more than the one before (rule 906.11, ADR 0249 rule 5). The
// keep rules (keepsCounter, counter_threat.go, and keepsAnswer,
// keep_answers.go) price a cast as spending one card, the right price
// for a Counterspell in hand. For the signature spell that card comes
// back; what each cast really uses up is the cheap cast, since the mana
// to cast it again grows by {2} each time and soon outgrows the board.
// The only other charge was the flat forward tax in valueOfCast, half a
// CommanderTax whatever the tally.
//
// In 24 four-seat heuristic Oathbreaker games on develop (seeds
// 26600000–26600011 and 26600100–26600111) the signature Counterspell
// was cast 24 times at opponents' spells. Seed 26600108 turn 11 cast it
// a third time, for {4}{U}{U}, at an Ichor Wellspring, and the seat
// whose Wellspring it was cast its own, for {2}{U}{U}, back. Seed
// 26600100 turn 12 cast it a second and third time at a Glorious Anthem
// and a Kinsbaile Aspirant, and the fourth, for {6}{U}{U}, at a Swords
// to Plowshares aimed at a Thopter token. Each priced one point above
// its target's threat at any tally after the first.
//
// So with the switch on, the keep bar of a signature spell cast from the
// command zone counts each {2} of tax the cast pays as one more card
// spent, as keepsCounter counts Force of Negation's pitched card: a
// third cast is kept below three times the bar a card in hand is kept
// below. The first cast is priced as before. A counter at a spell that
// takes the bot's commander, kills it, or answers a spell of its own
// worth more than the bar (counter_war_stake.go) is still cast.

// signatureTaxCards is how many cards' worth of answer the tax on cast
// spends beyond the card itself: the casts of a signature spell already
// made from the command zone (Config.SignatureKeepsItsTax), or zero.
func (p *Policy) signatureTaxCards(st *state, card *protocol.CardView, from string) int {
	if !p.cfg.SignatureKeepsItsTax || from != "command" || card == nil || !card.IsSignatureSpell || card.Owner != st.me {
		return 0
	}
	return st.commanderCasts(card.InstanceID)
}
