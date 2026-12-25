package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// search_enters_purpose.go is Config.SearchPricesEnters (#8111): a search
// pick that puts a permanent onto the battlefield, or into a hand that
// casts it by its next main, is also worth the card's declared enters
// purposes, priced as the cast prices them.
//
// The cast prices those purposes (resolvedValueFor → purposeValue), but a
// search priced each candidate by its body alone (searchValue, cardValue).
// So the same creature was worth more cast from hand than found by a
// tutor: Finale of Devastation priced Old One Eye as a 6/6 and left out its
// 5/5 Tyranid, and Hornet Queen as a 2/2 without its four Insects.
//
// What is added is purposeValue of the card's purpose set, at X 0 (the
// cast's own X is not the search's), when searchedCardComesSoon holds. It
// does not double-count the pick's other terms:
//
//   - the land-counted tokens (Avenger of Zendikar's Plants) are
//     searchLandTokensValue's, so their body is taken off the set here;
//   - #7317's searchEnterPayoffs prices what the bot's battlefield pays
//     for the entry, not the tokens' bodies or the purpose itself;
//   - #7411's tutorBoardValue scales the base price of removal and ramp
//     and reads no permanent's enters purpose.
//
// A search into the graveyard, a land, and an unimplemented card add
// nothing.

// searchEntersValue is the declared enters purposes of searched card c,
// priced as its cast prices them, when the search puts it where they come
// soon.
func (p *Policy) searchEntersValue(st *state, ch *protocol.PendingChoiceView, c *protocol.CardView) float64 {
	if !p.cfg.SearchPricesEnters || c == nil || c.Unimplemented || isLand(c) || intoYourGraveyard(ch) {
		return 0
	}
	if !isCreature(c) && !isPermanentSpell(c) {
		return 0
	}
	ps := cardPurpose(c)
	ps.landTokenBody = nil
	if !p.purposePriced(ps) || !p.searchedCardComesSoon(st, ch, c) {
		return 0
	}
	return p.purposeValue(st, ps, 0, c, false)
}
