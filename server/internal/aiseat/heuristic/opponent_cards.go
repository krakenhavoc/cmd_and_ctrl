package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// opponent_cards.go — #7270 (data29): a free cast of an opponent's card
// is priced as that card.
//
// Silent-Blade Oni ("look at that player's hand; you may cast a nonland
// card from it without paying its mana cost") and Extract Brain offer a
// cast of a card in an opponent's hand. castSource looked only in the
// bot's own zones, so valueOf priced the cast as an unknown card, a flat
// −1.20 under the decline's 0, and the bot never cast one: Eternal
// Witness, Polygoyf and Drowner of Hope declined off Extract Brain
// (data29, 395105 A, turn 6), Bloodline Necromancer off the Oni (395100
// A, turn 11).

// theirCastSource is the card id names in an opponent's hand or library,
// as the view shows it to the bot, controlled by the bot: the cast puts
// it under the bot's control, and the pricing reads a card the bot
// controls as its own. Nil when Config.CastSeesOpponentCards is off or
// the view does not show the card.
func (st *state) theirCastSource(id string) *protocol.CardView {
	if !st.castsTheirCards || st.view == nil {
		return nil
	}
	for i := range st.view.Seats {
		s := &st.view.Seats[i]
		if s.ID == st.me {
			continue
		}
		for _, zone := range []*protocol.ZoneView{&s.Hand, &s.Library} {
			for j := range zone.Cards {
				if zone.Cards[j].InstanceID == id {
					c := zone.Cards[j]
					c.Controller = st.me
					return &c
				}
			}
		}
	}
	return nil
}
