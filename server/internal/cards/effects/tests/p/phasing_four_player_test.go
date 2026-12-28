package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	theWarDoctorOracle     = "d97553bf-6763-4a7b-8d82-1b438a22aa62"
	tinStreetKrenko        = "e8065e1d-e937-4b56-8011-78f0d07328a0"
	captainLiberatorOracle = "26e92eb8-7a23-4e7e-be83-244bb6078606"
)

func phaseOutNow(t *testing.T, g *game.Game, ids ...uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.PhaseOutForEffect(uuid.Nil, ids...); err != nil {
			t.Fatal(err)
		}
	})
	for _, id := range ids {
		if !effectstest.PhasedOutInCatalogGame(g, id) {
			t.Fatalf("%s did not phase out", id)
		}
	}
}

// The War Doctor phases out with its attack trigger on the stack: the
// damage is read off it as it last existed (CR 113.7a, 608.2h).
func TestTheWarDoctorsAttackTriggerReadsItAsItPhasedOut(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	doctor := effectstest.PushCatalogPermanent(g, me.ID, "The War Doctor", "Legendary Creature — Time Lord Doctor", theWarDoctorOracle, false)
	g.WithWriteLock(func() { _ = g.AddCounterForEffect(doctor, game.CounterTime, 4) })
	effectstest.DeclareAttack(t, g, opp.ID, doctor)
	effectstest.PickPlayer(t, g, me.ID, opp.ID)
	before := opp.Life
	phaseOutNow(t, g, doctor)
	effectstest.PassPriorityAroundTable(t, g)
	if got := before - opp.Life; got != 4 {
		t.Fatalf("dealt %d damage, want 4", got)
	}
}

func TestKrenkoPhasedOutInResponseStillMakesGoblins(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	krenko := effectstest.PushCatalogPermanent(g, me.ID, "Krenko, Tin Street Kingpin", "Legendary Creature — Goblin", tinStreetKrenko, false)
	effectstest.DeclareAttack(t, g, opp.ID, krenko)
	phaseOutNow(t, g, krenko)
	n := len(g.Battlefield.Cards)
	effectstest.PassPriorityAroundTable(t, g)
	if got := len(g.Battlefield.Cards) - n; got != 1 {
		t.Fatalf("%d Goblins, want 1", got)
	}
}

// Captain America counts the Equipment "attached to him" as he last
// existed, and it phased out with him (CR 702.26g).
func TestCaptainAmericaPhasedOutInResponseCountsHisEquipment(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	captain := effectstest.PushCatalogPermanent(g, me.ID, "Captain America, Liberator", "Legendary Creature — Human Soldier Hero", captainLiberatorOracle, false)
	shield := effectstest.PushCatalogPermanent(g, me.ID, "Shield", "Artifact — Equipment", "", false)
	g.WithWriteLock(func() {
		_ = g.AttachForEffect(shield, game.TargetRef{Kind: game.TargetCard, ID: captain})
	})
	effectstest.DeclareAttack(t, g, opp.ID, captain)
	phaseOutNow(t, g, captain)
	n := len(g.Battlefield.Cards)
	effectstest.PassPriorityAroundTable(t, g)
	if got := len(g.Battlefield.Cards) - n; got != 1 {
		t.Fatalf("%d Soldiers, want 1", got)
	}
}

// The reading is dropped as the permanent phases back in: it is the same
// object, and nothing about it is "last known" any more (CR 702.26d).
func TestAPermanentThatPhasedBackInHasNoLastKnownRecord(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	bear := effectstest.PushCatalogPermanent(g, g.Seats[0].ID, "Bear", "Creature — Bear", "", false)
	phaseOutNow(t, g, bear)
	g.WithWriteLock(func() {
		if _, ok := g.LastKnownPermanentForEffect(bear); !ok {
			t.Error("a phased-out permanent is read as it last existed")
		}
		g.PhaseInForEffect(bear)
		if _, ok := g.LastKnownPermanentForEffect(bear); ok {
			t.Error("the record outlived the phase-out")
		}
	})
}
