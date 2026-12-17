package game

import "github.com/google/uuid"

// sacrifice_cost_bar.go — "Players can't pay life or sacrifice nonland
// permanents to cast spells or activate abilities." (Yasharn,
// Implacable Earth, #6167).
//
// A world rule its source carries on itself as the second-set bit
// PlayersCantPayLifeOrSacrificeNonlandToCastOrActivate (restrictions.go),
// derived from the battlefield on every question, so two sources compose
// and one leaving revokes nothing.
//
// CR 101.2: "can't" beats "can", and CR 118.3: a cost that can't be paid
// can't be paid. So while the rule is live a nonland permanent can pay
// no sacrifice COST: a spell's additional cost (casualty, bargain, "As an
// additional cost, sacrifice a creature"), an alternative cost (emerge),
// an activated ability's "Sacrifice this" or "Sacrifice a creature", and
// a mana ability's (a Treasure, Ashnod's Altar), CR 601.2h and CR 602.2b
// alike. A land still may: Yasharn names nonland permanents only, so a
// fetch land works.
//
// Every cost walk already asks one question of the permanent it would
// sacrifice, "can this be sacrificed" (#3275, cant_be_sacrificed.go).
// sacrificeCostBarredLocked is that question widened by this rule, and
// replaces it at the COST sites only: validateSacrificeCostLocked (the
// one check activations, mana abilities and additional costs share), the
// candidate list the view, the enumerator and the payability checks
// read, the alternative-cost walk, the sacrifice-the-grantor and
// sacrifice-all costs, and the auto-tapper. An effect's "sacrifice a
// creature" (an edict) and the sacrifice route itself still ask the
// narrower question: they are not costs.
//
// The life half is life_cost_bar.go's: cantPayLifeToCastOrActivateLocked
// reads this bit too, and CanPayLifeForManaAbilityLocked adds the mana
// abilities Karn's Sylex leaves alone.

// cantPayLifeOrSacrificeNonlandLocked reports whether a permanent on the
// battlefield carries the rule, read off the layered view. A phased-out
// source is not in the battlefield slice and stops nothing (CR 702.26b).
//
// Caller must hold g.mu (read or write).
func (g *Game) cantPayLifeOrSacrificeNonlandLocked() bool {
	if g == nil || g.Battlefield == nil {
		return false
	}
	for i := range g.Battlefield.Cards {
		if ExtraRestrictionsOn(&g.Battlefield.Cards[i]).Has(PlayersCantPayLifeOrSacrificeNonlandToCastOrActivate) {
			return true
		}
	}
	return false
}

// cantPayLifeOrSacrificeCreaturesLocked is cantPayLifeOrSacrificeNonlandLocked
// for Angel of Jubilation's narrower rule (S82 #5458): "Players can't pay
// life or sacrifice creatures to cast spells or activate abilities." The
// third-set bit PlayersCantPayLifeOrSacrificeCreaturesToCastOrActivate,
// read off the layered view of every permanent on the battlefield.
//
// Caller must hold g.mu (read or write).
func (g *Game) cantPayLifeOrSacrificeCreaturesLocked() bool {
	if g == nil || g.Battlefield == nil {
		return false
	}
	for i := range g.Battlefield.Cards {
		if ThirdRestrictionsOn(&g.Battlefield.Cards[i]).Has(PlayersCantPayLifeOrSacrificeCreaturesToCastOrActivate) {
			return true
		}
	}
	return false
}

// cantPayLifeToCastOrActivateAnyLocked is the life half both world rules
// share: Yasharn's and Angel of Jubilation's.
//
// Caller must hold g.mu (read or write).
func (g *Game) cantPayLifeToCastOrActivateAnyLocked() bool {
	return g.cantPayLifeOrSacrificeNonlandLocked() || g.cantPayLifeOrSacrificeCreaturesLocked()
}

// sacrificeCostBarredLocked reports whether the permanent `c` can't be
// sacrificed to pay a cost right now: it can't be sacrificed at all
// (#3275), or it is a nonland permanent while Yasharn's rule is live, or
// a creature while Angel of Jubilation's is.
// False for nil.
//
// Caller must hold g.mu.
func (g *Game) sacrificeCostBarredLocked(c *Card) bool {
	if c == nil {
		return false
	}
	// #6099: the static form only; a cost is never a trigger's doing.
	if g.permanentCantBeSacrificedStaticLocked(c) {
		return true
	}
	if !c.IsLand() && g.cantPayLifeOrSacrificeNonlandLocked() {
		return true
	}
	// Angel of Jubilation: a creature can't pay a sacrifice cost.
	return c.IsCreature() && g.cantPayLifeOrSacrificeCreaturesLocked()
}

// SacrificeCostBarredForEffect is sacrificeCostBarredLocked by instance
// ID, for the legal-move enumerator and the view. False for a card that
// is not on the battlefield.
//
// Caller must hold g.mu (read or write).
func (g *Game) SacrificeCostBarredForEffect(cardID uuid.UUID) bool {
	return g.sacrificeCostBarredLocked(findBattlefieldCard(g, cardID))
}

// WorldCostBars is what the battlefield's "players can't pay life or
// sacrifice …" world rules say for one read-only pass (#6753): Yasharn's
// nonland rule, Angel of Jubilation's creature rule, and the life-only
// rule (Karn's Sylex). Each is a walk of the whole battlefield through
// every permanent's layered view, and a caller that asks once per
// candidate (the auto-tap gather per sacrifice source, the legal
// enumeration per activated ability) made a pass O(permanents²). One
// WorldCostBars answers the whole pass with one walk.
//
// Only for a pass that does not change the game: a sacrifice or a
// permanent entering can change the answer.
type WorldCostBars struct {
	nonland, creatures, life bool
}

// worldCostBarsLocked walks the battlefield once for all three rules.
//
// Caller must hold g.mu (read or write).
func (g *Game) worldCostBarsLocked() WorldCostBars {
	var b WorldCostBars
	if g == nil || g.Battlefield == nil {
		return b
	}
	for i := range g.Battlefield.Cards {
		eff := g.Battlefield.Cards[i].Effective()
		b.nonland = b.nonland || eff.ExtraRestrictions.Has(PlayersCantPayLifeOrSacrificeNonlandToCastOrActivate)
		b.creatures = b.creatures || eff.ThirdRestrictions.Has(PlayersCantPayLifeOrSacrificeCreaturesToCastOrActivate)
		b.life = b.life || eff.Restrictions.Has(PlayersCantPayLifeToCastOrActivate)
	}
	return b
}

// WorldCostBarsForEffect is worldCostBarsLocked for the legal-move
// enumerator.
//
// Caller must hold g.mu (read or write).
func (g *Game) WorldCostBarsForEffect() WorldCostBars {
	return g.worldCostBarsLocked()
}

// CantPayLifeToCastOrActivate is cantPayLifeToCastOrActivateLocked
// answered from the pass's bars.
func (b WorldCostBars) CantPayLifeToCastOrActivate() bool {
	return b.life || b.nonland || b.creatures
}

// sacrificeCostBarredWithLocked is sacrificeCostBarredLocked with the
// world rules answered from the pass's bars.
//
// Caller must hold g.mu.
func (g *Game) sacrificeCostBarredWithLocked(c *Card, b WorldCostBars) bool {
	if c == nil {
		return false
	}
	if g.permanentCantBeSacrificedStaticLocked(c) {
		return true
	}
	if b.nonland && !c.IsLand() {
		return true
	}
	return b.creatures && c.IsCreature()
}

// SacrificeCostBarredWith is SacrificeCostBarredForEffect answered from
// the pass's bars.
//
// Caller must hold g.mu (read or write).
func (g *Game) SacrificeCostBarredWith(cardID uuid.UUID, b WorldCostBars) bool {
	return g.sacrificeCostBarredWithLocked(findBattlefieldCard(g, cardID), b)
}

// CanPayLifeToCastOrActivateWith is CanPayLifeToCastOrActivateLocked
// answered from the pass's bars.
//
// Caller must hold g.mu (read or write).
func (g *Game) CanPayLifeToCastOrActivateWith(p *Player, amount int, b WorldCostBars) bool {
	if amount <= 0 {
		return true
	}
	if b.CantPayLifeToCastOrActivate() {
		return false
	}
	return g.CanPayLifeLocked(p, amount)
}
