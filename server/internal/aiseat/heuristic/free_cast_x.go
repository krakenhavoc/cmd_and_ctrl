package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// free_cast_x.go — #7119: a discover cast at X=0 against the card in hand.
//
// A card cast without paying its mana cost has X = 0 (CR 107.3b), so
// Pantlaza's discover 4 hitting March of the Canonized casts it free and
// makes no Vampires. Discover's decline puts the card into its owner's
// hand (CR 701.57a), where it is cast later for a real X. The free cast
// was priced at what it does at X = 0 plus #3521's pass-closed urgency,
// and the decline at nothing, so the bot always took it.
//
// With Config.DiscoverHoldsXSpells a discover cast of a card whose
// printed cost has {X}, at X = 0, gives up the X it could pay from the
// hand: SpellPerMana for each mana the bot's own sources make beyond the
// card's other symbols. A cast still worth more than that is taken (and
// keeps its urgency); one that is not falls below the decline.

// discoverXForfeit is the value a discover cast at X = 0 gives up
// against the same card cast from hand at the X the bot's sources pay,
// 0 when that does not apply.
func (p *Policy) discoverXForfeit(st *state, card *protocol.CardView, cp castParams) float64 {
	if !p.cfg.DiscoverHoldsXSpells || card == nil || cp.ResolutionCast == "" || cp.XValue > 0 || !costHasX(card.ManaCost) {
		return 0
	}
	ch := st.choices[cp.ResolutionCast]
	if ch == nil || ch.MayCastKeyword != "discover" {
		return 0
	}
	x := st.manaSources() - manaValue(card.ManaCost, 0)
	if x <= 0 {
		return 0
	}
	return p.cfg.SpellPerMana * float64(x)
}
