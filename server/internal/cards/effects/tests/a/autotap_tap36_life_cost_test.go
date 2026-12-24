package testsa

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// autotap_tap36_life_cost_test.go — tap36 (#7937). The auto-tapper's pain
// budget is one less than the payer's life, so a click never takes them
// to 0. An activation's own "Pay N life" is paid after its mana, and the
// budget didn't count it: Greed ({B}, Pay 2 life) at 3 life was paid with
// City of Brass, and City's 1 damage then took its controller to 0.

const (
	greedOracle       = "1ff62220-be95-4901-b8d8-812b9a1a1b0a"
	cityOfBrassOracle = "f25351e3-539b-4bbc-b92d-6480acf4d722"
)

func greedBoard(t *testing.T, life int) (*game.Game, *game.Player, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	me.Life = life
	greed := effectstest.PushCatalogPermanent(g, me.ID, "Greed", "Enchantment", greedOracle, false)
	city := effectstest.PushCatalogPermanent(g, me.ID, "City of Brass", "Land", cityOfBrassOracle, false)
	return g, me, greed, city
}

func greedOffered(g *game.Game, me *game.Player, greed uuid.UUID) bool {
	for _, m := range legal.EnumerateFor(g, me.ID) {
		if m.Source == greed {
			return true
		}
	}
	return false
}

func TestAutoTapRefusesCityOfBrassWhenGreedsLifeLeavesNoRoom(t *testing.T) {
	g, me, greed, city := greedBoard(t, 3)
	if greedOffered(g, me, greed) {
		t.Error("Greed is offered at 3 life with only City of Brass to pay: the click would end at 0 life")
	}
	err := g.ActivateCatalogAbility(me.ID, greed, 0, game.ActivateAbilityParams{Strict: true, AutoTap: true})
	var short *game.InsufficientManaError
	if !errors.As(err, &short) {
		t.Fatalf("activation err = %v, want an InsufficientManaError", err)
	}
	if c := effectstest.FindBattlefieldCardByID(g, city); c == nil || c.Tapped {
		t.Error("City of Brass was tapped for a refused activation")
	}
	if me.Life != 3 {
		t.Errorf("life = %d, want 3: a refused activation pays nothing", me.Life)
	}
}

// Guard: at 4 life Greed's 2 and City's 1 leave 1, so it still pays.
func TestAutoTapStillPaysGreedWithCityOfBrassAtFourLife(t *testing.T) {
	g, me, greed, city := greedBoard(t, 4)
	if !greedOffered(g, me, greed) {
		t.Error("Greed is not offered at 4 life")
	}
	if err := g.ActivateCatalogAbility(me.ID, greed, 0, game.ActivateAbilityParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("activation: %v", err)
	}
	if c := effectstest.FindBattlefieldCardByID(g, city); c == nil || !c.Tapped {
		t.Error("City of Brass should pay the {B}")
	}
	if me.Life != 2 {
		t.Errorf("life = %d, want 2 before City's trigger resolves", me.Life)
	}
}

// Guard: a painless source still pays at 3 life.
func TestAutoTapStillPaysGreedWithASwampAtThreeLife(t *testing.T) {
	g, me, greed, _ := greedBoard(t, 3)
	swamp := effectstest.BlbB1Push(g, me.ID, "Swamp", "Basic Land — Swamp", "", 0, 0)
	if err := g.ActivateCatalogAbility(me.ID, greed, 0, game.ActivateAbilityParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("activation: %v", err)
	}
	if c := effectstest.FindBattlefieldCardByID(g, swamp); c == nil || !c.Tapped {
		t.Error("the Swamp should pay the {B}")
	}
}
