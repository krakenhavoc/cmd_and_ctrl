package testsu

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CR 800.4m: what a departed player's card does "until the end of your
// next turn" or "until your next end step" ends as that turn would have
// begun.

func TestSingleCombatsBanEndsAsItsDepartedCastersNextTurnWouldHaveBegun(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	caster, next := g.Seats[0], g.Seats[1]
	effectstest.CastCatalogSpell(t, g, "Single Combat", "Sorcery", "822ef47e-3f1b-40a6-8c5c-fea3d7deba5b", nil)
	effectstest.PassPriorityAroundTable(t, g)
	if err := g.Concede(caster.ID); err != nil {
		t.Fatal(err)
	}
	if g.Seats[g.Turn.ActiveSeat] != next {
		t.Fatalf("active seat %d, want 1", g.Turn.ActiveSeat)
	}
	if err := effectstest.CastCatalogSpellErr(t, g, "Bear", "Creature — Bear", "", nil); err == nil {
		t.Fatal("the ban ended with its caster; it lasts until their next turn would have begun")
	}
	effectstest.AdvanceToMainOf(t, g, 2)
	effectstest.AdvanceToMainOf(t, g, 3)
	// The caster's turn would have come here.
	effectstest.AdvanceToMainOf(t, g, 1)
	if err := effectstest.CastCatalogSpellErr(t, g, "Bear", "Creature — Bear", "", nil); err != nil {
		t.Errorf("the ban outlived the turn its caster would have had: %v", err)
	}
}

func TestRoccosExileWindowEndsAsItsDepartedControllersNextTurnWouldHaveBegun(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	leaver, me := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	card := uuid.New()
	me.Library.PushTop(game.Card{InstanceID: card, Name: "Quick Trick", TypeLine: "Instant", Owner: me.ID, Controller: me.ID})
	g.WithWriteLock(func() {
		g.Battlefield.PushTop(game.Card{InstanceID: uuid.New(), Name: "Rocco, Street Chef", TypeLine: "Legendary Creature — Elf Druid",
			OracleID: "071f5b4b-6a1e-4dc3-9c08-b79713191811", Owner: leaver.ID, Controller: leaver.ID})
	})
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(card) {
		t.Fatal("Rocco did not exile the top card")
	}
	if err := g.Concede(leaver.ID); err != nil {
		t.Fatal(err)
	}
	playable := func() bool {
		ok := false
		g.ReadSnapshot(func() {
			for i := range me.CastPermissions {
				ok = ok || g.CastPermissionActiveForEffect(&me.CastPermissions[i], me.ID)
			}
		})
		return ok
	}
	effectstest.AdvanceToMainOf(t, g, 1)
	if !playable() {
		t.Fatal("the card stopped being playable as Rocco's controller left")
	}
	effectstest.AdvanceToMainOf(t, g, 3)
	effectstest.AdvanceToMainOf(t, g, 1)
	if playable() {
		t.Error("the card is still playable after the turn Rocco's controller would have had")
	}
}
