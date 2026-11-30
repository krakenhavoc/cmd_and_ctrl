package testsu

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// valleymaker_test.go — #5458 (S82): "{T}, Sacrifice a Mountain: This
// creature deals 3 damage to target creature. {T}, Sacrifice a Forest:
// Choose a player. That player adds {G}{G}{G}."

const valleymakerOracle = "57098671-016e-4adb-ba7d-ab2dd2bc34e3"

// The clause it was skipped for: the chosen player gets {G}{G}{G}, as the
// ability resolves (CR 605.3b), and only a Forest pays.
func TestValleymakerGivesTheChosenPlayerThreeGreen(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	vm := effectstest.B12Push(g, me.ID, "Valleymaker", "Creature — Giant Shaman", valleymakerOracle, 5, 5)
	mountain := effectstest.PushLandFor(g, me.ID, "Mountain", "Basic Land — Mountain")
	forest := effectstest.PushLandFor(g, me.ID, "Forest", "Basic Land — Forest")

	if err := g.ActivateManaAbility(me.ID, vm, 0, game.ManaAbilityParams{ChosenPlayer: opp.ID, SacrificeIDs: []uuid.UUID{mountain}}); err == nil {
		t.Fatal("a Mountain paid \"Sacrifice a Forest\"")
	}
	if effectstest.B16Tapped(t, g, vm) || !g.Battlefield.Contains(mountain) {
		t.Fatal("the refused activation paid something")
	}
	if err := g.ActivateManaAbility(me.ID, vm, 0, game.ManaAbilityParams{ChosenPlayer: opp.ID, SacrificeIDs: []uuid.UUID{forest}}); err != nil {
		t.Fatalf("activate for the opponent: %v", err)
	}
	if g.Battlefield.Contains(forest) || !effectstest.B16Tapped(t, g, vm) {
		t.Error("the cost was not paid")
	}
	if opp.ManaPool.CountColor("G") != 3 || opp.ManaPool.Total() != 3 || me.ManaPool.Total() != 0 {
		t.Errorf("pools: me %v opp %v, want {G}{G}{G} in the opponent's", me.ManaPool, opp.ManaPool)
	}
	if len(g.PendingChoices) != 0 {
		t.Errorf("a printed {G}{G}{G} asked something: %+v", g.PendingChoices)
	}

	// Choosing yourself is an ordinary three green.
	vm2 := effectstest.B12Push(g, me.ID, "Valleymaker", "Creature — Giant Shaman", valleymakerOracle, 5, 5)
	forest2 := effectstest.PushLandFor(g, me.ID, "Forest", "Basic Land — Forest")
	if err := g.ActivateManaAbility(me.ID, vm2, 0, game.ManaAbilityParams{ChosenPlayer: me.ID, SacrificeIDs: []uuid.UUID{forest2}}); err != nil {
		t.Fatalf("activate for myself: %v", err)
	}
	if me.ManaPool.CountColor("G") != 3 {
		t.Errorf("my pool = %v, want {G}{G}{G}", me.ManaPool)
	}
}

func TestValleymakerSacrificesAMountainToDealThreeDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	vm := effectstest.B12Push(g, me.ID, "Valleymaker", "Creature — Giant Shaman", valleymakerOracle, 5, 5)
	forest := effectstest.PushLandFor(g, me.ID, "Forest", "Basic Land — Forest")
	mountain := effectstest.PushLandFor(g, me.ID, "Mountain", "Basic Land — Mountain")
	target := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 3)

	if err := g.ActivateCatalogAbility(me.ID, vm, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(target), SacrificeIDs: []uuid.UUID{forest}}); err == nil {
		t.Fatal("a Forest paid \"Sacrifice a Mountain\"")
	}
	effectstest.ApaActivate(t, g, me, vm, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(target), SacrificeIDs: []uuid.UUID{mountain}})
	if g.Battlefield.Contains(mountain) {
		t.Error("the Mountain was not sacrificed")
	}
	if g.Battlefield.Contains(target) {
		t.Error("the 3/3 survived 3 damage")
	}
	if !effectstest.B16Tapped(t, g, vm) {
		t.Error("Valleymaker did not tap")
	}
}
