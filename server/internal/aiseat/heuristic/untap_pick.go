package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// untap_pick.go prices a free untap pick (#3615): "untap up to five
// lands" (Peregrine Drake, Time Spiral, Finale of Revelation, Teferi,
// Hero of Dominaria's delayed untap). The engine asks it as a
// choose_cards prompt with the `untap` destination, over every tapped
// land at the table, and "choose nothing" is offered first.
//
// Before, the prompt fell to choose_cards' flat score, so the
// enumerator's first answer won and the Drake untapped nothing. A land
// the bot controls untaps into mana it can spend, and an opponent's
// untaps into mana for that opponent, so each of the bot's own is worth
// untapPickOwn and each of another seat's costs as much. Choosing
// nothing is worth zero, so the bot names every land of its own the
// prompt allows and none of anyone else's.

// chooseUntap is game.ChooseUntap on the wire.
const chooseUntap = "untap"

// untapPickOwn is what one of the bot's own lands untapped is worth. It
// only has to order the answers: the most lands of its own first.
const untapPickOwn = 1.0

// untapPickValue prices one answer to an untap pick.
func (st *state) untapPickValue(ids []string, lookup func(string) *protocol.CardView) float64 {
	var v float64
	for _, id := range ids {
		c := lookup(id)
		if c == nil {
			continue
		}
		if c.Controller == st.me {
			v += untapPickOwn
		} else {
			v -= untapPickOwn
		}
	}
	return v
}
