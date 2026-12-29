package game

import "github.com/google/uuid"

// turn_effects_view.go prepares, once per view, what the three "ends with
// this turn" readers ask of the resolved effects (#10072).
//
// TemporaryKeywordsForEffect, TemporaryPTForEffect and
// CreatureOnlyThisTurnForEffect each walk every ScopedEffect for the one
// card asked about, and for each effect rebuild what it gives, its
// affected predicate and a source Card. None of that depends on the card.
// The view asks all three for every permanent, so a token board with many
// until-end-of-turn grants paid cards × effects allocations per frame:
// on curated table 3 seed 15903033 (578 permanents) that was 209 s of an
// 863 s game. TurnEffects does the per-effect work once and answers the
// three questions per card from it, with the same answers in the same
// order.

// TurnEffects is the resolved effects that give keywords, change power
// and toughness, or add the Creature type, read once from g. It is a
// snapshot: build it under g.mu and use it under the same hold, before
// anything changes the effects or the board.
type TurnEffects struct {
	g    *Game
	rows []turnEffectRow
}

type turnEffectRow struct {
	// keywords is what the effect gives (ModLoseAllAbilities gives
	// keywords back in the same effect), nil when it gives none.
	keywords []string
	// power and toughness are its "gets +P/+T"; readsPT is set when it
	// changes them at all, unreadablePT when it switches or fixes them.
	power, toughness      int
	readsPT, unreadablePT bool
	addsCreature          bool
	scoped                func(*Card, *Game, *Card) bool
	source                *Card
	members               map[uuid.UUID][]AffectedObject
	endsThisTurn          bool
}

// TurnEffectsLocked reads g's resolved effects for the readers below.
// Caller must hold g.mu.
func (g *Game) TurnEffectsLocked() *TurnEffects {
	t := &TurnEffects{g: g}
	if g == nil {
		return t
	}
	for i := range g.ScopedEffects {
		e := &g.ScopedEffects[i]
		var r turnEffectRow
		for _, m := range e.Mods {
			switch m.Kind {
			case ModAddKeywords, ModLoseAllAbilities, ModLoseAllAbilitiesExceptMana:
				r.keywords = append(r.keywords, m.Keywords...)
			case ModModifyPT:
				r.power += m.Power
				r.toughness += m.Toughness
			case ModSwitchPT, ModLockPT:
				r.unreadablePT = true
			case ModAddTypes:
				if containsFold(m.Types, "Creature") {
					r.addsCreature = true
				}
			}
		}
		r.readsPT = r.power != 0 || r.toughness != 0 || r.unreadablePT
		if len(r.keywords) == 0 && !r.readsPT && !r.addsCreature {
			continue
		}
		r.source = &Card{InstanceID: e.Source.ID, Name: e.SourceName, Controller: e.Controller}
		if e.Scope != ScopeNone {
			r.scoped = scopePredicate(e.Scope, e.Controller)
		} else {
			r.members = make(map[uuid.UUID][]AffectedObject, len(e.Affected))
			for _, a := range e.Affected {
				r.members[a.ID] = append(r.members[a.ID], a)
			}
		}
		r.endsThisTurn = e.Duration.Kind == UntilEndOfTurn && g.durationExpiredLocked(e.Duration, true)
		t.rows = append(t.rows, r)
	}
	return t
}

// applies is affectedPredicate (or the live rule's scopePredicate) for
// the row's effect, asked of c.
func (t *TurnEffects) applies(r *turnEffectRow, c *Card) bool {
	if r.scoped != nil {
		return r.scoped(c, t.g, r.source)
	}
	for _, a := range r.members[c.InstanceID] {
		if !memberMatches(a, c) {
			continue
		}
		if a.Controller != uuid.Nil && c.Controller != a.Controller {
			continue
		}
		return true
	}
	return false
}

// TemporaryKeywords is Game.TemporaryKeywordsForEffect for c.
func (t *TurnEffects) TemporaryKeywords(c *Card) []string {
	if t == nil || t.g == nil || c == nil {
		return nil
	}
	var temporary, lasting []string
	for i := range t.rows {
		r := &t.rows[i]
		if len(r.keywords) == 0 || !t.applies(r, c) {
			continue
		}
		if r.endsThisTurn {
			temporary = append(temporary, r.keywords...)
		} else {
			lasting = append(lasting, r.keywords...)
		}
	}
	if len(temporary) == 0 {
		return nil
	}
	var out []string
	has := effectiveOf(c).Abilities
	for _, kw := range temporary {
		if !containsFold(has, kw) || containsFold(lasting, kw) || containsFold(out, kw) ||
			(!c.faceDownPermanent() && containsFold(printedShared(c).Abilities, kw)) {
			continue
		}
		out = append(out, kw)
	}
	return out
}

// TemporaryPT is Game.TemporaryPTForEffect for c.
func (t *TurnEffects) TemporaryPT(c *Card) (power, toughness int) {
	if t == nil || t.g == nil || c == nil {
		return 0, 0
	}
	for i := range t.rows {
		r := &t.rows[i]
		if !r.readsPT || !t.applies(r, c) {
			continue
		}
		if r.unreadablePT {
			return 0, 0
		}
		if r.endsThisTurn {
			power += r.power
			toughness += r.toughness
		}
	}
	return power, toughness
}

// creatureOnlyThisTurnFromEffects is the resolved-effect half of
// CreatureOnlyThisTurnForEffect: whether some effect adds the Creature
// type to c, and whether every one that does ends with this turn.
func (t *TurnEffects) creatureOnlyThisTurnFromEffects(c *Card) (temporary, lasting bool) {
	for i := range t.rows {
		r := &t.rows[i]
		if !r.addsCreature || !t.applies(r, c) {
			continue
		}
		if !r.endsThisTurn {
			return false, true
		}
		temporary = true
	}
	return temporary, false
}
