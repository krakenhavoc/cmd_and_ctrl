package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	actOfTreasonOracle     = "9d08af23-9f4a-4097-9abc-3b17475ab744"
	theWarDoctorOracle     = "d97553bf-6763-4a7b-8d82-1b438a22aa62"
	tinStreetKrenko        = "e8065e1d-e937-4b56-8011-78f0d07328a0"
	captainLiberatorOracle = "26e92eb8-7a23-4e7e-be83-244bb6078606"
	reanimateOracle        = "a044474a-cd72-4e9d-bd8d-a08f2de9cdc0"
)

func phasedPermanent(t *testing.T, g *game.Game, id uuid.UUID) game.Card {
	t.Helper()
	var out game.Card
	found := false
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		for _, c := range g.BattlefieldCardsForEffect() {
			if c.InstanceID == id {
				out, found = c, true
			}
		}
	})
	if !found {
		t.Fatalf("%s is not on the battlefield", id)
	}
	return out
}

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

// Seat 0 steals seat 2's creature, phases its board out with Teferi's
// Protection and concedes. The ruling: "If you leave the game before your
// next untap step, it phases in as the next untap step begins after your
// turn would have begun" (CR 702.26n), and the control effect is over.
func TestAStolenPermanentPhasesBackInAfterItsThiefLeavesTheGame(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	thief, owner := g.Seats[0], g.Seats[2]
	bear := effectstest.PushCatalogPermanent(g, owner.ID, "Bear", "Creature — Bear", "", false)
	effectstest.CastCatalogSpell(t, g, "Act of Treason", "Sorcery", actOfTreasonOracle,
		[]game.TargetRef{{Kind: game.TargetCard, ID: bear}})
	effectstest.PassPriorityAroundTable(t, g)
	if c := phasedPermanent(t, g, bear); c.Controller != thief.ID {
		t.Fatal("Act of Treason took nothing")
	}
	effectstest.CastCatalogSpell(t, g, "Teferi's Protection", "Instant", effectstest.TeferisProtectionOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.PhasedOutInCatalogGame(g, bear) {
		t.Fatal("the stolen creature phases out with the rest")
	}
	effectstest.PassTurnsTo(t, g, 1)
	if err := g.Concede(thief.ID); err != nil {
		t.Fatal(err)
	}
	for _, seat := range []int{2, 3} {
		effectstest.PassTurnsTo(t, g, seat)
		if !effectstest.PhasedOutInCatalogGame(g, bear) {
			t.Fatalf("seat %d's untap step comes before the departed player's turn would have begun", seat)
		}
	}
	effectstest.PassTurnsTo(t, g, 1)
	if effectstest.PhasedOutInCatalogGame(g, bear) {
		t.Fatal("the creature never phases back in")
	}
	if c := phasedPermanent(t, g, bear); c.Controller != owner.ID {
		t.Fatal("it returns under its owner's control")
	}
}

// A creature another player owns that entered under the departed player's
// control was never anyone else's to get back: it is exiled (CR 800.4a),
// not returned to the table.
func TestAReanimatedPermanentIsExiledWhenItsPhasedOutControllerLeaves(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, owner := g.Seats[0], g.Seats[2]
	bear := uuid.New()
	g.WithWriteLock(func() {
		owner.Graveyard.PushTop(game.Card{InstanceID: bear, Name: "Bear", TypeLine: "Creature — Bear",
			Power: 2, Toughness: 2, Owner: owner.ID, Controller: owner.ID})
	})
	effectstest.CastCatalogSpell(t, g, "Reanimate", "Sorcery", reanimateOracle,
		[]game.TargetRef{{Kind: game.TargetCard, ID: bear}})
	effectstest.PassPriorityAroundTable(t, g)
	if phasedPermanent(t, g, bear).Controller != me.ID {
		t.Fatal("Reanimate did not take it")
	}
	phaseOutNow(t, g, bear)
	effectstest.PassTurnsTo(t, g, 1)
	if err := g.Concede(me.ID); err != nil {
		t.Fatal(err)
	}
	for _, seat := range []int{2, 3, 1} {
		effectstest.PassTurnsTo(t, g, seat)
	}
	effectstest.SettleStateBasedActions(t, g)
	if g.Battlefield.Contains(bear) || effectstest.PhasedOutInCatalogGame(g, bear) || !g.Exile.Contains(bear) {
		t.Fatal("it is exiled")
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
