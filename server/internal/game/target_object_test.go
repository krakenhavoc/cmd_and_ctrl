package game

import (
	"testing"

	"github.com/google/uuid"
)

// aimedAt puts a spell of `caster` that targets `ids` on the stack, with
// the record its announcement makes.
func aimedAt(g *Game, caster uuid.UUID, ids ...uuid.UUID) *StackItem {
	item := &StackItem{ID: uuid.New(), Controller: caster}
	for _, id := range ids {
		item.Targets = append(item.Targets, TargetRef{Kind: TargetCard, ID: id})
	}
	if g.StackMeta == nil {
		g.StackMeta = map[uuid.UUID]*StackItem{}
	}
	g.StackMeta[item.ID] = item
	g.recordTargetObjectsLocked(item.ID, item.Targets)
	return item
}

// dieAndReturn sends the permanent to the graveyard and back, which keeps
// its instance ID (a return from exile gives the card a new one).
func dieAndReturn(t *testing.T, g *Game, id, controller uuid.UUID) {
	t.Helper()
	if err := g.SacrificePermanentForEffect(id); err != nil {
		t.Fatal(err)
	}
	if err := g.ReturnFromGraveyardUnderControlForEffect(id, ZoneBattlefield, controller); err != nil {
		t.Fatal(err)
	}
	if _, ok := g.battlefieldCardLocked(id); !ok {
		t.Fatal("the creature did not come back under the same ID")
	}
}

// Phasing out and back, or changing controller, does not make a permanent a
// new object, so a spell that targeted it still finds it.
func TestATargetThatPhasedOrChangedControllerIsTheSameObject(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	me, opp := g.Seats[0].ID, g.Seats[1].ID
	bear := pushPhasingTestCard(g, me, "Grizzly Bears", "Creature — Bear")
	g.WithWriteLock(func() {
		item := aimedAt(g, opp, bear)
		_ = g.PhaseOutForEffect(uuid.Nil, bear)
		g.PhaseInForEffect(bear)
		if !g.TargetStillLegalForEffect(item, item.Targets[0]) {
			t.Error("a creature that phased out and in is no longer the target")
		}
		if !g.GainControlForEffect(uuid.New(), bear, opp, g.UntilEndOfTurnDuration(), "test") {
			t.Fatal("the control change did nothing")
		}
		g.RecomputeLayersIfStaleLocked()
		if !g.TargetStillLegalForEffect(item, item.Targets[0]) {
			t.Error("a creature that changed controller is no longer the target")
		}
	})
}

// Two targets, and one left and came back in response: only that one is
// illegal, before the spell starts to resolve and after.
func TestOnlyTheTargetThatCameBackIsIllegal(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	me, opp := g.Seats[0].ID, g.Seats[1].ID
	left := pushPhasingTestCard(g, me, "Left", "Creature — Bear")
	stayed := pushPhasingTestCard(g, me, "Stayed", "Creature — Bear")
	g.WithWriteLock(func() {
		item := aimedAt(g, opp, left, stayed)
		dieAndReturn(t, g, left, me)
		for _, when := range []string{"before", "after"} {
			if g.TargetStillLegalForEffect(item, item.Targets[0]) {
				t.Errorf("%s resolution began: the creature that came back is still a legal target", when)
			}
			if !g.TargetStillLegalForEffect(item, item.Targets[1]) {
				t.Errorf("%s resolution began: the creature that stayed is no longer a legal target", when)
			}
			g.settleSpellTargetsLocked(item)
		}
	})
}

// "Sacrifice it, then return it": the resolution moved the target itself, so
// a later instruction still finds it.
func TestATargetTheResolutionItselfReturnedStaysLegal(t *testing.T) {
	for name, settle := range map[string]func(*Game, *StackItem){
		"spell":   (*Game).settleSpellTargetsLocked,
		"ability": (*Game).settleAbilityTargetsLocked,
	} {
		t.Run(name, func(t *testing.T) {
			g := newFourPlayerActiveGame(t)
			me := g.Seats[0].ID
			bear := pushPhasingTestCard(g, me, "Grizzly Bears", "Creature — Bear")
			g.WithWriteLock(func() {
				item := aimedAt(g, me, bear)
				settle(g, item)
				dieAndReturn(t, g, bear, me)
				if !g.TargetStillLegalForEffect(item, item.Targets[0]) {
					t.Error("the creature the spell returned is no longer its target")
				}
			})
		})
	}
}
