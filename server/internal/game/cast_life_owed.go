package game

import (
	"fmt"

	"github.com/google/uuid"
)

// cast_life_owed.go — the life a cast pays besides its mana (#8676).
//
// tap71 (#8664) made CastSpell's auto-tap plan with the cast's own life
// off the pain budget (CastSpellParams.lifeOwed), so City of Brass never
// pays the last pip of a Toxic Deluge that leaves the caster at 0. The
// auto-tap preview (GET /games/{id}/auto-tap-preview) plans the same
// payment and has to owe the same life, or the cast modal lists City as
// the source and the confirm is then refused. Both read it here:
// castSpellLocked through castLifeOwed with the pieces it has already
// settled, the preview through CastLifeOwed, which settles them as
// PriceCast does.

// castLifeOwed is the life a cast pays besides its mana and its
// Phyrexian symbols: the commander tax paid in life (CR 903.8), what
// its targets add (#3860), the additional and optional costs' fixed and
// "pay X life" life at the announced X (planLife), and the alternative
// cost's life. CR 119.4 checks the caster's life against this sum plus
// the Phyrexian life, and the auto-tap's pain budget leaves it out.
func castLifeOwed(commanderLife, targetTax int, plan []costPayment, x int, alt *AlternativeCost) int {
	owed := commanderLife + targetTax + planLife(plan, x)
	if alt != nil {
		owed += alt.Life
	}
	return owed
}

// WithPhyrexianLife is the whole life an announcement pays: `life` from
// the rest of its cost, plus 2 for each of the `symbols` Phyrexian
// symbols it pays with life (CR 107.4f). CR 119.4 compares this sum, not
// each part, with the player's life total.
func WithPhyrexianLife(life, symbols int) int {
	return life + max(symbols, 0)*PhyrexianLifePerSymbol
}

// announcedLifeRefusalLocked refuses a cast (CR 601.2h) or a non-mana
// activation (CR 602.2b) whose whole life cost `p` can't pay, before any
// of it is paid (#9403): two life costs that each fit the life total
// alone need not fit together. `name` is the card, for the message.
//
// Caller must hold g.mu.
func (g *Game) announcedLifeRefusalLocked(p *Player, name string, life, symbols int) error {
	owed := WithPhyrexianLife(life, symbols)
	if g.CanPayLifeToCastOrActivateLocked(p, owed) {
		return nil
	}
	return fmt.Errorf("%w: %s cannot pay the %d life %s costs (CR 119.4, CR 119.8)", ErrInvalidParam, p.Name, owed, name)
}

// CastLifeOwed is castLifeOwed for the cast `params` announces of
// `card` by `playerID`, settled as PriceCast settles the price: the
// permission, the face, the alternative cost claimed, the either/or
// branch, the optional costs, escalate's extra modes and the targets.
// 0 for an announcement that can't be settled (the cast refuses it
// anyway). Read-only; takes the read lock.
func (g *Game) CastLifeOwed(playerID uuid.UUID, card Card, params CastSpellParams) int {
	owed := 0
	g.ReadSnapshot(func() {
		owed = g.castLifeOwedLocked(playerID, card, params)
	})
	return owed
}

// castLifeOwedLocked is the body of CastLifeOwed. Caller must hold g.mu.
func (g *Game) castLifeOwedLocked(playerID uuid.UUID, card Card, params CastSpellParams) int {
	p := g.playerByIDLocked(playerID)
	if p == nil {
		return 0
	}
	srcKind, _ := castZoneFromWire(params.FromZone)
	grant := g.CastPermissionForFaceLocked(playerID, card, srcKind, params.AlternativeCost, params.Face)
	face, ok := faceForCastLocked(card, params.Face, grant, playerID, params.AlternativeCost)
	if !ok {
		return 0
	}
	params.Face = face
	params = withAlternativeCostX(card.OracleID, params)
	card.SetFace(face)
	if params.Fuse {
		card.materialiseFused()
	}
	// ADR 0202: the spell's own targets, as CastSpell judges the
	// alternative cost against them, and the whole list for the tax
	// (CR 702.47d).
	main, _ := splitSplicedRefs(params.Targets)
	alt, err := g.resolveAlternativeCostLocked(playerID, card, srcKind, grant, params.AlternativeCost, main)
	if err != nil {
		return 0
	}
	addCost, err := ChosenAdditionalCost(AdditionalCostFor(CatalogKey(card)), params.CostBranch)
	if err != nil {
		return 0
	}
	plan := castCostPayments(addCost, g.OptionalCostsForCastLocked(playerID, card), params.OptionalCosts)
	plan = append(plan, escalatePayments(ModeSpecFor(CatalogKey(card)), params.Modes)...)
	plan = append(plan, altCostPlanPayments(alt)...)
	_, commanderLife := commanderTaxLocked(p, card, params.FromZone)
	return castLifeOwed(commanderLife, g.castTargetTaxLocked(playerID, card, params.Targets), plan, params.XValue, alt)
}

// ActivationLifeOwed is the life an activation of a cost shaped `cost`
// on `source` pays after its mana, at the announced X (#8676): the life
// ActivateCatalogAbility takes off its auto-tap's pain budget (#7937),
// read by the same function (AbilityLifeCostAtXLocked). 0 for a count
// whose key is not registered. Read-only; takes the read lock.
func (g *Game) ActivationLifeOwed(activator, source uuid.UUID, cost AbilityCost, x int) int {
	owed := 0
	g.ReadSnapshot(func() {
		if life, ok := g.AbilityLifeCostAtXLocked(activator, source, cost, x); ok {
			owed = life
		}
	})
	return owed
}
