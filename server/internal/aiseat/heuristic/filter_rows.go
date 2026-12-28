package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// filter_rows.go is #9555's Config.FilterRowsPriced: what a mana permanent that
// makes the bot no extra mana is worth to cast.
//
// permanentValue prices any noncreature permanent with a mana ability as a
// mana source, 1.00, less than the card it costs (Weights.Hand). A real
// rock is cast anyway, for its ramp premium or by idleRock, and both ask
// for repeatable mana. Prophetic Prism and Barrels of Blasting Jelly only
// turn one mana into another, Mimic makes its mana once, and Dragonbroods'
// Relic taps a creature, which the auto-tapper never does
// (opaque_rider_mana.go). So neither applied, and the bot held them all
// game beside idle lands: the card the Prism draws, the 5 damage and the
// Dragon counted for nothing.
//
// Only the cast reads it. On the battlefield the permanent keeps the mana
// source's price, so what sacrificing it costs does not change.

// filterRowsCastValue is what the price of a permanent by what it does
// (utilityPermanentValue, ADR 0126 §3) adds over the mana source's price
// for card. It is zero unless card is a noncreature, nonland permanent
// whose mana abilities net no repeatable mana and that has a triggered or
// activated ability besides, one that works on the battlefield
// (worksOnceCast). A one-shot source (Lotus Petal, #6666) keeps
// its own price.
func (p *Policy) filterRowsCastValue(card *protocol.CardView) float64 {
	if !p.cfg.FilterRowsPriced || card == nil || len(card.ManaAbilities) == 0 ||
		isCreature(card) || isLand(card) || isType(card, "planeswalker") ||
		repeatableMana(card) > 0 || oneShotCard(card) ||
		!slices.ContainsFunc(card.AbilityRows, worksOnceCast) {
		return 0
	}
	w := p.cfg.Weights
	return max(w.utilityPermanentValue(card)-w.permanentValue(card), 0)
}

// worksOnceCast reports whether r is a triggered or activated ability that
// does something once its card is cast: not a static one, which on these
// cards is "Enters tapped.", nor one that discards the card from the hand
// (Moonsnare Prototype's channel).
func worksOnceCast(r protocol.AbilityRowView) bool {
	return r.Kind != "static" && !strings.Contains(r.Label, "Discard this card")
}
