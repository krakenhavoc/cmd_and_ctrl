package game

import (
	"testing"

	"github.com/google/uuid"
)

// targeting_bar_scope_test.go — the live-rule form of the "can't be the target
// of spells or abilities your opponents control" record (Veilstone Amulet,
// S82 gap batch d091, #5594): a record with a scope covers the creatures its
// controller has now AND those that arrive later (CR 611.2c), and only theirs.

func TestScopedTargetingBarCoversYourCreaturesIncludingLaterOnes(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	early := pushCreatureToBattlefield(t, g, me)
	theirs := pushCreatureToBattlefield(t, g, opp)
	g.WithWriteLock(func() {
		if !g.RegisterScopedRuleEffectForEffect(uuid.New(), ScopeYourCreatures, me.ID,
			[]Mod{CantBeTargetedByOpponentsMod()}, g.UntilEndOfTurnDuration(), "test bar") {
			t.Fatal("the record was not registered")
		}
	})
	late := pushCreatureToBattlefield(t, g, me)
	g.WithWriteLock(func() {
		for _, id := range []uuid.UUID{early, late} {
			c := g.findBattlefieldCardLocked(id)
			if g.canBeTargetedByLocked(c, ZoneBattlefield, TargetSource{Controller: opp.ID}) {
				t.Errorf("an opponent could target %s", c.Name)
			}
			if !g.canBeTargetedByLocked(c, ZoneBattlefield, TargetSource{Controller: me.ID}) {
				t.Errorf("the controller could not target %s", c.Name)
			}
		}
		c := g.findBattlefieldCardLocked(theirs)
		if !g.canBeTargetedByLocked(c, ZoneBattlefield, TargetSource{Controller: me.ID}) {
			t.Error("an opponent's creature was covered by the record")
		}
	})
}
