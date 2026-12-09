package game

import (
	"testing"

	"github.com/google/uuid"
)

// unearth_cost_alternative_test.go — S11-03 (#6479): "you may pay {0} rather
// than pay the unearth cost of the first unearth ability you activate each
// turn" (Highway Reaver) is open to the clause's controller while its
// condition holds, until they activate an unearth ability this turn, and it
// twins an unearth row only.

func TestUnearthCostAlternativeIsFirstEachTurnAndUnearthOnly(t *testing.T) {
	const oracle = "test-unearth-alternative"
	prev := CatalogUnearthCostAlternatives
	t.Cleanup(func() { CatalogUnearthCostAlternatives = prev })
	open := true
	CatalogUnearthCostAlternatives = func(key string) []EquipCostAlternative {
		if BaseCatalogKey(key) != oracle {
			return nil
		}
		return []EquipCostAlternative{{Label: "free unearth", Cost: "{0}", FirstEachTurn: true,
			Condition: func(*Game, uuid.UUID) bool { return open }}}
	}
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	modifierSource(t, g, me, "Reaver", oracle)
	rows := []ActivatedAbilityShape{
		{Label: "Unearth {B}", Cost: AbilityCost{Mana: "{B}"}, Unearth: true},
		{Label: "{T}: Draw", Cost: AbilityCost{Mana: "{1}"}},
	}
	twins := func(who *Player) []EquipTwin {
		var out []EquipTwin
		g.WithWriteLock(func() { out = g.EquipTwinsLocked(who.ID, Card{}, rows, nil) })
		return out
	}
	tw := twins(me)
	if len(tw) != 1 || tw[0].Of != 0 || tw[0].Shape.Cost.Mana != "{0}" || !tw[0].Shape.Unearth {
		t.Fatalf("twins %+v; want one {0} twin of the unearth row", tw)
	}
	if got := twins(opp); len(got) != 0 {
		t.Errorf("the opponent of the clause's controller has twins %+v", got)
	}
	open = false
	if got := twins(me); len(got) != 0 {
		t.Errorf("a clause whose condition fails still twins: %+v", got)
	}
	open = true
	g.bumpPlayerTally(me.ID, func(p *PlayerTurnTally) { p.UnearthActivations++ })
	if got := twins(me); len(got) != 0 {
		t.Errorf("the alternative is still open after an unearth activation this turn: %+v", got)
	}
}
