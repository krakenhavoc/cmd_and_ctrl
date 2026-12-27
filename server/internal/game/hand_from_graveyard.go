package game

import (
	"slices"

	"github.com/google/uuid"
)

// hand_from_graveyard.go answers what a card in hand would still be good
// for if it were discarded (#7242): a land a standing permission lets its
// owner play from the graveyard (Titania, Nature's Force and a Forest),
// and a card one of the owner's own reanimations could return (Persist in
// hand, Lord Windgrace's −3). The engine's own permission and target
// predicates decide, so a reader needs neither the card's text nor its
// name.

// HandFromGraveyard is one hand card that would still be of use in its
// owner's graveyard.
type HandFromGraveyard struct {
	Card uuid.UUID
	// Playable: the card is a land and a standing permission its owner
	// holds now would let them play it from the graveyard.
	Playable bool
	// ReturnedBy are the owner's other hand cards, and permanents they
	// control with an activated row, that declare a reanimation
	// (TargetPurpose.Reanimates) whose target clause would take the card.
	ReturnedBy []uuid.UUID
}

// reanimationClause is one declared reanimation the player could aim.
type reanimationClause struct {
	id   uuid.UUID
	src  TargetSource
	spec *TargetSpec
}

// HandFromGraveyardForEffect lists the player's hand cards that would
// still be of use in their graveyard, in hand order; nil when none is.
// Caller must hold g.mu with fresh layers.
func (g *Game) HandFromGraveyardForEffect(playerID uuid.UUID) []HandFromGraveyard {
	p := g.playerByIDLocked(playerID)
	if p == nil || p.Eliminated || p.Hand == nil || len(p.Hand.Cards) == 0 {
		return nil
	}
	clauses := g.reanimationClausesLocked(p)
	var perms []CastPermission
	for i := range p.Hand.Cards {
		if p.Hand.Cards[i].IsLand() {
			// Standing permissions only: a resolved "until end of turn"
			// one is over before a land discarded at cleanup is played.
			perms = g.standingCastPermissionsLocked(p)
			break
		}
	}
	if len(clauses) == 0 && len(perms) == 0 {
		return nil
	}
	restrictions := g.activeTargetingRestrictionsLocked()
	var out []HandFromGraveyard
	for i := range p.Hand.Cards {
		c := &p.Hand.Cards[i]
		use := HandFromGraveyard{Card: c.InstanceID}
		if c.IsLand() {
			for j := range perms {
				if perms[j].Zone == ZoneGraveyard && g.standingPermissionOpensLocked(p.ID, &perms[j], *c, ZoneGraveyard) {
					use.Playable = true
					break
				}
			}
		}
		for _, r := range clauses {
			if r.id != c.InstanceID && g.graveyardClauseAdmitsLocked(restrictions, r.src, r.spec, c) {
				use.ReturnedBy = append(use.ReturnedBy, r.id)
			}
		}
		if use.Playable || len(use.ReturnedBy) > 0 {
			out = append(out, use)
		}
	}
	return out
}

// reanimationClausesLocked gathers the single target clauses p's hand
// spells and permanents' activated rows declare as reanimations. A clause
// bounded by X or by a total is left out: whether it takes a card depends
// on what is announced beside it.
func (g *Game) reanimationClausesLocked(p *Player) []reanimationClause {
	var out []reanimationClause
	add := func(c *Card, spec *TargetSpec, purpose Purpose) {
		if r, ok := reanimationClauseOf(p.ID, c, spec, purpose); ok {
			out = append(out, r)
		}
	}
	for i := range p.Hand.Cards {
		c := &p.Hand.Cards[i]
		if !c.IsLand() {
			add(c, TargetSpecFor(catalogKeyOf(c)), CardPurposeOfPtr(c))
		}
	}
	if g.Battlefield != nil {
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			if c.Controller != p.ID {
				continue
			}
			for _, a := range activatedAbilitiesOf(c) {
				add(c, a.Targets, a.Purpose)
			}
		}
	}
	return out
}

// reanimationClauseOf is the reanimation c declares on spec, its single
// graveyard target clause; false for any other clause.
func reanimationClauseOf(playerID uuid.UUID, c *Card, spec *TargetSpec, purpose Purpose) (reanimationClause, bool) {
	if spec == nil || spec.ClauseCount() > 1 || spec.Total != nil || boundStatistic(spec) != "" || !purpose.reanimatesFirstTarget() {
		return reanimationClause{}, false
	}
	for _, z := range spec.Zones {
		if z == ZoneGraveyard {
			return reanimationClause{id: c.InstanceID, src: SourceObject(playerID, c), spec: spec}, true
		}
	}
	return reanimationClause{}, false
}

// ReanimationsAmongForEffect is, for each creature card of `deck`, a seat's
// own cards, the names of the deck's spells whose declared reanimation would
// take it from its owner's graveyard (#8549): Persist takes no legendary
// creature. It reads what the cards print, not the board, so a player who
// built the deck knows it before the game. A creature that leaves the
// graveyard on its own (CardLeavesGraveyard) is left out.
// Caller must hold g.mu with fresh layers.
func (g *Game) ReanimationsAmongForEffect(playerID uuid.UUID, deck []*Card) map[string][]string {
	clauses := map[string]reanimationClause{}
	for _, c := range deck {
		if c.IsLand() {
			continue
		}
		if r, ok := reanimationClauseOf(playerID, c, TargetSpecFor(catalogKeyOf(c)), CardPurposeOfPtr(c)); ok {
			clauses[c.Name] = r
		}
	}
	if len(clauses) == 0 {
		return nil
	}
	out := map[string][]string{}
	for _, c := range deck {
		if _, done := out[c.Name]; done || !c.IsCreature() || CardLeavesGraveyard(*c) {
			continue
		}
		for name, r := range clauses {
			if r.id != c.InstanceID && g.graveyardClauseAdmitsLocked(nil, r.src, r.spec, c) {
				out[c.Name] = append(out[c.Name], name)
			}
		}
		slices.Sort(out[c.Name])
	}
	return out
}

// reanimatesFirstTarget reports a declared reanimation on slot 0.
func (p Purpose) reanimatesFirstTarget() bool {
	if p.Targets == nil {
		return false
	}
	for _, t := range *p.Targets {
		if t.Slot == 0 && t.Reanimates {
			return true
		}
	}
	return false
}

// graveyardClauseAdmitsLocked reports whether the clause would take c, a
// card in a hand, were it in its owner's graveyard: specMatchesLocked's
// per-card gates, asked with the zone it would be in.
func (g *Game) graveyardClauseAdmitsLocked(rs targetingRestrictions, src TargetSource, spec *TargetSpec, c *Card) bool {
	src = src.forClause(spec)
	return g.canBeTargetedWithLocked(rs, c, ZoneGraveyard, src) &&
		!spec.excludesSource(src, c.InstanceID) &&
		(spec.CardOK == nil || spec.CardOK(g, src.Controller, src.lend(*c), ZoneGraveyard)) &&
		spec.sourceAdmits(g, src, *c)
}
