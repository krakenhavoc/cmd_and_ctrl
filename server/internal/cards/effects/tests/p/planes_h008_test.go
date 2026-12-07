package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// waffle_hovel_test.go — Waffle Hovel (S82 GAP9 seam S9-02, batch h008,
// #6479): the first plane with an activated ability, on the real
// Planechase table.

var h008Waffle = effectstest.PlaneFixture{Oracle: "5ed0c26d-3801-497e-92aa-49627e0625a1", Name: "Waffle Hovel", TypeLine: "Plane — Atlanta"}

func h008Foods(g *game.Game, p uuid.UUID) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == p && c.IsToken() && c.HasSubtype("Food") {
			n++
		}
	}
	return n
}

func h008Settle(t *testing.T, g *game.Game) {
	t.Helper()
	for range 12 {
		effectstest.PassPriorityAroundTable(t, g)
		if len(g.PendingChoices) == 0 && g.Stack.Size() == 0 && len(g.PendingTriggers) == 0 {
			return
		}
	}
}

func TestWaffleHovelIsRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, h008Waffle)
}

func TestWaffleHovelActivatesFromTheCommandZoneAndTheFightMakesAFood(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, h008Waffle)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	mine := effectstest.B12Creature(g, me.ID, "Big Bear", "Creature — Bear", 5, 5)
	theirs := effectstest.B12Creature(g, opp.ID, "Small Bear", "Creature — Bear", 2, 2)
	targets := []game.TargetRef{{Kind: game.TargetCard, ID: mine}, {Kind: game.TargetCard, ID: theirs}}

	// Only the planar controller may activate it (CR 901.6).
	effectstest.B06AddMana(opp, "C", "C", "C", "C", "C")
	if err := g.ActivateCatalogAbility(opp.ID, plane.InstanceID, 0, game.ActivateAbilityParams{Strict: true, Targets: targets}); err == nil {
		t.Fatal("a player who is not the planar controller activated the plane")
	}
	// It needs {5}.
	effectstest.B06AddMana(me, "C", "C", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, plane.InstanceID, 0, game.ActivateAbilityParams{Strict: true, Targets: targets}); err == nil {
		t.Fatal("activated with four mana")
	}
	effectstest.B06AddMana(me, "C")
	if err := g.ActivateCatalogAbility(me.ID, plane.InstanceID, 0, game.ActivateAbilityParams{Strict: true, Targets: targets}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	h008Settle(t, g)
	if g.Battlefield.Contains(theirs) {
		t.Error("the opponent's creature survived the fight")
	}
	if !g.Battlefield.Contains(mine) {
		t.Error("your creature died")
	}
	// The fight is one by a creature you control: one Food.
	if n := h008Foods(g, me.ID); n != 1 {
		t.Errorf("you have %d Foods after the fight, want 1", n)
	}
}

func TestWaffleHovelIsOfferedToThePlanarControllerOnly(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, h008Waffle)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.B12Creature(g, me.ID, "Big Bear", "Creature — Bear", 5, 5)
	effectstest.B12Creature(g, opp.ID, "Small Bear", "Creature — Bear", 2, 2)
	effectstest.B06AddMana(me, "C", "C", "C", "C", "C")
	effectstest.B06AddMana(opp, "C", "C", "C", "C", "C")
	offered := func(seat uuid.UUID) bool {
		for _, m := range legal.EnumerateFor(g, seat) {
			if m.Type == legal.TypeActivateAbility && m.Source == plane.InstanceID {
				return true
			}
		}
		return false
	}
	if !offered(me.ID) {
		t.Error("the enumerator does not offer the planar controller the plane's ability")
	}
	if offered(opp.ID) {
		t.Error("the enumerator offers the plane's ability to a player who is not the planar controller")
	}
	// The view carries the rows on the plane's card for the planar
	// controller alone. A plane turned face up is known to every seat;
	// the harness put this one there by hand.
	g.WithWriteLock(func() {
		var seats []uuid.UUID
		for _, p := range g.Seats {
			seats = append(seats, p.ID)
		}
		g.PlanarFaceUp.Cards[0].AddKnowersAll(seats)
	})
	raw := protocol.ViewOfGame(g)
	rows := func(viewer uuid.UUID) int {
		v := protocol.FilterViewFor(raw, viewer.String())
		if v.Planechase == nil || len(v.Planechase.FaceUp) != 1 {
			t.Fatalf("view has no face-up plane")
		}
		return len(v.Planechase.FaceUp[0].ZoneAbilities)
	}
	if n := rows(me.ID); n != 1 {
		t.Errorf("the planar controller's view has %d ability rows on the plane, want 1", n)
	}
	if n := rows(opp.ID); n != 0 {
		t.Errorf("an opponent's view has %d ability rows on the plane, want 0", n)
	}
}

func TestWaffleHovelMakesAFoodWheneverYouAttack(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, h008Waffle)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	a := effectstest.B12Creature(g, me.ID, "Attacker A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, me.ID, "Attacker B", "Creature — Bear", 2, 2)
	effectstest.DeclareAttack(t, g, opp.ID, a, b)
	h008Settle(t, g)
	// One attack declaration is one trigger, however many attack.
	if n := h008Foods(g, me.ID); n != 1 {
		t.Errorf("you have %d Foods after attacking with two, want 1", n)
	}
}

func TestWaffleHovelPlaneswalkAwayDrawsForTheMostFood(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, h008Waffle)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.PushToken(g, opp.ID, effects.FoodToken())
	hands := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		hands[p.ID] = p.Hand.Size()
	}
	g.WithWriteLock(func() {
		if err := g.PlaneswalkForEffect(me.ID); err != nil {
			t.Fatalf("PlaneswalkForEffect: %v", err)
		}
	})
	h008Settle(t, g)
	for _, p := range g.Seats {
		want := hands[p.ID]
		if p.ID == opp.ID {
			want += 2
		}
		if p.Hand.Size() != want {
			t.Errorf("%s has %d cards, want %d", p.Name, p.Hand.Size(), want)
		}
	}
}
