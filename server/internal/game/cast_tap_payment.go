package game

import "github.com/google/uuid"

// cast_tap_payment.go — #7706: the legal enumerator's read of a cast's
// convoke (CR 702.51a) or improvise (CR 702.126a) clause, so a spell
// that mana alone can't pay, and mana plus taps can, is offered as a
// move. The engine already accepts such a cast (CastSpellParams.TapIDs,
// tap_cost.go); these two functions let the enumerator build one the
// way CastSpell validates and prices it (#544).

// CastTapPaymentOptionsForEffect is the convoke or improvise clause a
// cast of `card` announced with `params` may pay by tapping, and the
// untapped permanents `caster` controls that may tap for it, in board
// order. Nil and no options for a card with no such clause, and for the
// clauses the enumerator does not pay: a waterbend (its own added
// cost, #1310 pays an activation's), untap convoke, and a chain of two
// tap costs (Hama's waterbend of a convoke spell, #4177), whose shared
// list splits between the links.
//
// The options are the ones validateTapPermanentsCostLocked accepts: you
// control it, it is untapped, it can become tapped (S11-06), and the
// clause's spec matches it without targeting it.
//
// The *ForEffect surface: caller must hold g.mu.
func (g *Game) CastTapPaymentOptionsForEffect(caster uuid.UUID, card Card, params CastSpellParams) (*TapPermanentsCost, []uuid.UUID) {
	tc := g.tapCostForCastParamsLocked(caster, card, params)
	if tc.Empty() || tc.HasChain() || tc.Extra != "" || tc.Untaps || tc.InCost {
		return nil, nil
	}
	var out []uuid.UUID
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != caster || c.Tapped || g.CantBecomeTappedLocked(c) {
			continue
		}
		if !g.specMatchLocked(SourceChooser(caster), tc.Spec, TargetRef{Kind: TargetCard, ID: c.InstanceID}, false) {
			continue
		}
		out = append(out, c.InstanceID)
	}
	if len(out) == 0 {
		return nil, nil
	}
	return tc, out
}

// CastCostAfterTapsForEffect is `cost`, a cast's priced cost before its
// tap payment, less what params.TapIDs pay: the subtraction
// costAfterModifiersLocked makes, choice of coloured symbols included
// (#8099: a green-white creature pays the {W} seven Forests can't).
//
// The *ForEffect surface: caller must hold g.mu.
func (g *Game) CastCostAfterTapsForEffect(caster uuid.UUID, card Card, cost ParsedCost, params CastSpellParams) ParsedCost {
	if len(params.TapIDs) == 0 {
		return cost
	}
	return g.costAfterTapsChoosingLocked(cost, g.playerByIDLocked(caster), card, params, func(c ParsedCost) []ParsedCost { return []ParsedCost{c} })
}

// CastTapBudgetForEffect is how many permanents a cast announced with
// `params` may tap for its tap cost: castTapBudgetLocked, the number
// CastSpell's validator refuses a longer TapIDs against. ok is false for
// a card with no tap cost, and for an announcement that can't be priced
// (a graveyard card castable only for an alternative cost, announced
// without it).
//
// The *ForEffect surface: caller must hold g.mu.
func (g *Game) CastTapBudgetForEffect(caster uuid.UUID, card Card, params CastSpellParams) (budget int, ok bool) {
	p := g.playerByIDLocked(caster)
	tc := g.tapCostForCastParamsLocked(caster, card, params)
	if p == nil || tc.Empty() {
		return 0, false
	}
	if _, _, err := g.printedCostLocked(p, card, params); err != nil {
		return 0, false
	}
	budget, _, _ = g.castTapBudgetLocked(p, card, params, tc)
	return budget, true
}

// CastTapShape is what the taps of a convoke or improvise cast may pay,
// for the client's picker (#9407): at most Max permanents, of which
// Generic may pay generic mana whatever they are, and each other pays one
// of Symbols, the coloured symbols beyond it, by its colour (convoke
// alone). A {2/B} counts in Generic as {2}.
type CastTapShape struct {
	Max     int        `json:"max"`
	Generic int        `json:"generic"`
	Symbols [][]string `json:"symbols,omitempty"`
}

// CastTapShapeFor is the CastTapShape of the cast `params` announces of
// `card`, already on the face it is cast as (CastPrice.Card), measured
// against the cost castTapBudgetLocked measures. ok is false for a card
// with neither keyword, for a waterbend and for a chain. Read-only; takes
// the read lock.
func (g *Game) CastTapShapeFor(caster uuid.UUID, card Card, params CastSpellParams) (shape CastTapShape, ok bool) {
	g.ReadSnapshot(func() {
		p := g.playerByIDLocked(caster)
		tc := g.tapCostForCastParamsLocked(caster, card, params)
		if p == nil || tc.Empty() || tc.HasChain() || tc.Extra != "" || tc.InCost {
			return
		}
		budget, total, checked := g.castTapBudgetLocked(p, card, params, tc)
		if !checked {
			return
		}
		shape = CastTapShape{Max: budget, Generic: genericPayable(total, params.XValue)}
		if tc.ColorClause {
			for _, r := range total.settledForPayment(params.XValue).Required {
				if !r.isTwobrid() && !r.SourceOnly() {
					shape.Symbols = append(shape.Symbols, append([]string(nil), r.Options...))
				}
			}
		}
		ok = true
	})
	return shape, ok
}
