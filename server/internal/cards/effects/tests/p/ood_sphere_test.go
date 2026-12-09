package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

var oodSphere = effectstest.PlaneFixture{Oracle: "8bf638e5-8325-48ca-9039-37a19761ef56", Name: "Ood Sphere", TypeLine: "Plane — Horsehead Nebula"}

func TestOodSphereIsRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, oodSphere)
}

// Song of the Ood: every player's noncreature spells have convoke while the
// plane is face up, and creature spells do not.
func TestOodSphereGivesEveryPlayersNoncreatureSpellsConvoke(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, oodSphere)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	planeswalkToPlane(t, g, oodSphere.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	sorcery := game.Card{InstanceID: uuid.New(), Name: "Test Sorcery", TypeLine: "Sorcery", ManaCost: "{2}", Owner: opp.ID, Controller: opp.ID}
	bear := game.Card{InstanceID: uuid.New(), Name: "Test Bear", TypeLine: "Creature — Bear", ManaCost: "{2}", Owner: opp.ID, Controller: opp.ID}
	g.ReadSnapshot(func() {
		for _, who := range []uuid.UUID{me.ID, opp.ID} {
			if !g.TapPermanentsCostForCastLocked(who, sorcery, game.ZoneHand).HasConvoke() {
				t.Errorf("a noncreature spell cast by %v has no convoke under Ood Sphere", who)
			}
			if g.TapPermanentsCostForCastLocked(who, bear, game.ZoneHand).HasConvoke() {
				t.Errorf("a creature spell cast by %v has convoke", who)
			}
		}
	})
	g.WithWriteLock(func() {
		if err := g.PlaneswalkForEffect(me.ID); err != nil {
			t.Fatalf("PlaneswalkForEffect: %v", err)
		}
	})
	g.ReadSnapshot(func() {
		if g.TapPermanentsCostForCastLocked(opp.ID, sorcery, game.ZoneHand).HasConvoke() {
			t.Error("convoke outlasted the plane")
		}
	})
}

// Red-Eye: chaos goads the chosen creature of each opponent; until the
// planar controller's next turn it can't become tapped except by attacking.
func TestOodSphereRedEyeGoadsAndHoldsUntapped(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, oodSphere)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	planeswalkToPlane(t, g, oodSphere.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	other := effectstest.B12Creature(g, opp.ID, "Their Other Bear", "Creature — Bear", 2, 2)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)

	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	ch := effectstest.PickTargetPrompt(t, g)
	if err := g.ResolvePickTarget(ch.ID, ch.Chooser, effectstest.CardRef(mine)); err == nil {
		t.Fatal("a creature the planar controller controls was accepted")
	}
	effectstest.AnswerPickTarget(t, g, theirs)
	effectstest.PassPriorityAroundTable(t, g)

	var goaded, held, otherHeld bool
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == theirs {
				goaded = c.IsGoadedBy(me.ID)
			}
		}
		held = g.CantBecomeTappedByIDLocked(theirs)
		otherHeld = g.CantBecomeTappedByIDLocked(other)
	})
	if !goaded || !held {
		t.Fatalf("after Red-Eye: goaded %v, can't become tapped %v", goaded, held)
	}
	if otherHeld {
		t.Error("a creature nobody chose can't become tapped")
	}
	g.WithWriteLock(func() {
		_ = g.TapTargetForEffect(theirs)
		_ = g.TapTargetForEffect(other)
	})
	for _, c := range g.Battlefield.Cards {
		if c.InstanceID == theirs && c.Tapped {
			t.Error("an effect tapped the held creature")
		}
		if c.InstanceID == other && !c.Tapped {
			t.Error("an effect did not tap the free creature")
		}
	}
}
