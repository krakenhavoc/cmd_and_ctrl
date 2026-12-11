package game

import "github.com/google/uuid"

// DetainRestrictions is everything a detained permanent loses (CR
// 701.35a): it can't attack or block, and its activated abilities,
// mana abilities among them, can't be activated. The Detain primitive
// (cards/effects/detain.go) registers exactly this set, until its
// controller's next turn.
const DetainRestrictions = CantAttackOrBlock | CantActivate | CantActivateMana

// DetainedByForEffect names the sources detaining the permanent cardID
// (#6530): each live record pinned to it that adds exactly
// DetainRestrictions until a player's next turn, which is what detain
// is (CR 701.35a). Oldest first, a source named once. Nil for a card
// that is not on the battlefield, or that nothing detains. For the
// view's "Detained" chip; the restriction itself is enforced through
// the layer-6 record like any other.
//
// Caller must hold g.mu (read or write).
func (g *Game) DetainedByForEffect(cardID uuid.UUID) []string {
	c := findBattlefieldCard(g, cardID)
	if c == nil {
		return nil
	}
	var out []string
	for i := range g.ScopedEffects {
		e := &g.ScopedEffects[i]
		if e.Scope != ScopeNone || e.Duration.Kind != UntilYourNextTurn || !detainsRecord(e) {
			continue
		}
		if !affectedPredicate(e.Affected)(c, g, nil) {
			continue
		}
		name := e.SourceName
		if name == "" {
			name = "Detain"
		}
		seen := false
		for _, n := range out {
			seen = seen || n == name
		}
		if !seen {
			out = append(out, name)
		}
	}
	return out
}

func detainsRecord(e *ScopedEffect) bool {
	for _, m := range e.Mods {
		if m.Kind == ModAddRestrictions && m.Restrictions == DetainRestrictions {
			return true
		}
	}
	return false
}
