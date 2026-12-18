package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// one_shot_cast.go — #6666: the cast of a permanent whose whole use is
// spending itself once (Lotus Petal, Lion's Eye Diamond, Wayfarer's
// Bauble) is not charged the card it spends.
//
// A cast pays Weights.Hand for the card leaving the hand. Lotus Petal's
// cast was its board value less that charge, −0.20, and it was cast in 2
// of 17 seat-games (Lion's Eye Diamond 0 of 12) in #3615's round-7
// never-cast sweep. But such a card does nothing in hand, and cast it
// keeps the same use for later: nothing is given up. With
// Config.PriceOneShotCasts its cast is not charged the card.
//
// #6759 (one_shot.go, Config.CrackOneShots) prices the other half, the
// row that sacrifices a one-shot source on the battlefield. What Lotus
// Petal's or Lion's Eye Diamond's mana buys is still not priced: the turn
// plan does not count a one-shot mana source (docs/bot.md, "Rituals,
// Lotus Petal, Treasures and the Altars are not priced as mana sources").

// oneShotCard reports whether c, a card being cast, is a one-shot
// permanent: not a land, a creature or a planeswalker, with no triggered
// or static row, and at least one activated or mana ability, every one of
// which sacrifices it. A card in hand carries its activated rows as
// `ability_rows` labels only, read for "Sacrifice <name>" or "Sacrifice
// this"; a mana ability says so (`sacrifice_cost`).
func oneShotCard(c *protocol.CardView) bool {
	if c == nil || isLand(c) || isCreature(c) || isType(c, "planeswalker") || !isPermanentSpell(c) {
		return false
	}
	n := 0
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		switch r.Kind {
		case "triggered", "static":
			return false
		case "activated":
			if len(c.ActivatedAbilities) > 0 {
				continue // counted below
			}
			if !sacrificesItself(c, r.Label) {
				return false
			}
			n++
		}
	}
	for i := range c.ActivatedAbilities {
		if !c.ActivatedAbilities[i].SacrificeSelf {
			return false
		}
		n++
	}
	for i := range c.ManaAbilities {
		if !c.ManaAbilities[i].SacrificeCost {
			return false
		}
		n++
	}
	return n > 0
}

// sacrificesItself reports whether an activated row's label, before its
// colon, sacrifices the card itself.
func sacrificesItself(c *protocol.CardView, label string) bool {
	cost, _, ok := strings.Cut(label, ":")
	if !ok {
		return false
	}
	return strings.Contains(cost, "Sacrifice "+c.Name) || strings.Contains(cost, "Sacrifice this")
}
