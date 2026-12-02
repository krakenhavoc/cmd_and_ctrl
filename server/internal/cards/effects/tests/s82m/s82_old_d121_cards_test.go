package testss82m

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d121_cards_test.go — Champions of Kamigawa stragglers, S82 OLD gap
// batch d121 (#5603), played through the real catalog entries.

const (
	oldD121OnesOracle   = "1bbddbd2-9c85-4a1d-87aa-0c2eb2e0fb73"
	oldD121CavernOracle = "3debfa0d-9945-4a85-a714-7c3d3d74de4e"
	oldD121AkubaOracle  = "1cc00abb-b130-48a2-95f9-f1f986cd75d4"
)

func TestOldD121CardsAreRegisteredAndWhole(t *testing.T) {
	for oracle, name := range map[string]string{
		oldD121OnesOracle: "Wandering Ones", oldD121CavernOracle: "Waterveil Cavern", oldD121AkubaOracle: "Wicked Akuba",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestOldD121WaterveilCavernColourlessDoesNotFreezeAndTheColouredAbilityDoes(t *testing.T) {
	for _, c := range []struct {
		name   string
		colour string
		frozen bool
	}{{"colourless", "C", false}, {"blue", "U", true}, {"black", "B", true}} {
		t.Run(c.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			effectstest.AdvanceToMain(t, g)
			land := effectstest.PushCatalogPermanent(g, me.ID, "Waterveil Cavern", "Land", oldD121CavernOracle, false)
			idx := 1
			if c.colour == "C" {
				idx = 0
			}
			params := game.ManaAbilityParams{Colors: []string{c.colour}}
			if c.colour == "C" {
				params = game.ManaAbilityParams{}
			}
			if err := g.ActivateManaAbility(me.ID, land, idx, params); err != nil {
				t.Fatalf("tap for %s: %v", c.colour, err)
			}
			if cols := effectstest.Batch01PoolColors(me); len(cols) != 1 || cols[0] != c.colour {
				t.Errorf("pool %v, want {%s}", cols, c.colour)
			}
			// This player's own next untap step has just happened.
			effectstest.AdvanceToUpkeepOf(t, g, 0)
			if tapped := effectstest.BattlefieldCardFor(g, land).Tapped; tapped != c.frozen {
				t.Errorf("tapped after the next untap step = %v, want %v", tapped, c.frozen)
			}
		})
	}
}

func TestOldD121WaterveilCavernRefusesAColourItDoesNotPrint(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	land := effectstest.PushCatalogPermanent(g, me.ID, "Waterveil Cavern", "Land", oldD121CavernOracle, false)
	if err := g.ActivateManaAbility(me.ID, land, 1, game.ManaAbilityParams{Colors: []string{"R"}}); err == nil {
		t.Error("a colour the land does not print was accepted")
	}
}

func TestOldD121WickedAkubaCanTargetOnlyAPlayerItDamaged(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	akuba := effectstest.PushCatalogPermanent(g, me.ID, "Wicked Akuba", "Creature — Spirit", oldD121AkubaOracle, false)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(akuba, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.PassPriorityAroundTable(t, g)
	third := g.Seats[2]
	effectstest.FillPoolColored(me, "B", 2)
	if err := g.ActivateCatalogAbility(me.ID, akuba, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{effectstest.PlayerTarget(third.ID)}}); err == nil {
		t.Error("a player the Akuba did not damage was accepted")
	}
	before := opp.Life
	if err := g.ActivateCatalogAbility(me.ID, akuba, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != before-1 {
		t.Errorf("life %d, want %d", opp.Life, before-1)
	}
}
