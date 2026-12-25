package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_return_value.go is Config.OwnReturnPricesCreatures (#8012): a
// spell that returns every creature card from the bot's own graveyard is
// priced by the creatures that come back.
//
// Storm of Souls ("Return all creature cards from your graveyard to the
// battlefield. Each of them is a 1/1 Spirit with flying in addition to
// its other types.") declared nothing and took the flat cast price,
// +2.40, whatever the graveyard held. In data76's seed 7676400, round 9,
// the bot sat at 1 life with seven creature cards there (Blade Splicer,
// Thopter Engineer, Hanged Executioner among them) and cast Junk Winder
// (+6.27) instead; it was offered 23 times in three games and never cast.
//
// The card now declares ReturnsOwnGraveyard "creatures" (#7709's field,
// whose empty graveyard already refuses the cast) and the size each one
// returns as (ReturnedPower, ReturnedToughness, ReturnedKeywords). With
// the switch on the cast adds what each returned creature is worth as a
// creature spell's body is (fuel.go's resolvedValueFor: its board value,
// discounted by SickCreature), at the declared size with its own
// abilities kept.
// Only a creature return is read: a return of another class (Redress
// Fate's artifacts and enchantments) keeps its price.

// ownReturnCreaturesValue is what a declared return of every creature
// card in the bot's graveyard adds to its position. False with the
// switch off or for a card that declares no such return.
func (p *Policy) ownReturnCreaturesValue(st *state, c *protocol.CardView) (float64, bool) {
	if !p.cfg.OwnReturnPricesCreatures || c == nil || c.Unimplemented || c.Purpose == nil ||
		c.Purpose.ReturnsOwnGraveyard != "creatures" || st.seat == nil {
		return 0, false
	}
	var gain float64
	for i := range st.seat.Graveyard.Cards {
		g := &st.seat.Graveyard.Cards[i]
		if !isCreature(g) || g.InstanceID == c.InstanceID {
			continue
		}
		gain += st.w.permanentValue(returnedBody(g, c.Purpose))
	}
	// They arrive summoning-sick, as a creature spell does (fuel.go's
	// resolvedValueFor).
	return gain * st.w.SickCreature, true
}

// returnedBody is graveyard creature card g as purpose pp returns it: at
// the declared size with the declared keywords added, untapped, under
// the bot's control. As printed when pp declares no size.
func returnedBody(g *protocol.CardView, pp *protocol.PurposeView) *protocol.CardView {
	body := *g
	body.Tapped, body.SummoningSick = false, false
	if pp.ReturnedToughness > 0 {
		body.Power, body.Toughness = pp.ReturnedPower, pp.ReturnedToughness
	}
	if pp.ReturnedKeywords != "" {
		body.Abilities = append([]string(nil), g.Abilities...)
		for _, k := range strings.Split(pp.ReturnedKeywords, ",") {
			if k = strings.TrimSpace(k); k != "" && !hasKeyword(&body, k) {
				body.Abilities = append(body.Abilities, k)
			}
		}
	}
	return &body
}
