package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// gargantuan_gorilla_test.go — S82 seam pay-unless-sacrificed-object (#5458, #5634).

const gargantuanGorillaOracle = "8314bdf5-1539-4215-949e-f46584cb43bb"

func TestGargantuanGorillaIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(gargantuanGorillaOracle)
	if !ok {
		t.Fatal("Gargantuan Gorilla is not in the catalog")
	}
	if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("completeness %v with %d caveats, want Full with none", spec.Completeness, len(spec.Caveats))
	}
}

func gargantuanGorillaUpkeepSetup(t *testing.T, lands ...string) (*game.Game, *game.Player, uuid.UUID, []uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[1]
	gorilla := effectstest.B12Push(g, me.ID, "Gargantuan Gorilla", "Creature — Ape", gargantuanGorillaOracle, 7, 7)
	var ids []uuid.UUID
	for _, typeLine := range lands {
		ids = append(ids, effectstest.B12Push(g, me.ID, "Land", typeLine, "", 0, 0))
	}
	effectstest.AdvanceTo(t, g, game.StepUpkeep)
	effectstest.PassPriorityAroundTable(t, g)
	return g, me, gorilla, ids
}

func gargantuanGorillaHasTrample(g *game.Game, id uuid.UUID) bool {
	return effectstest.HasKeywordOf(g, id, "trample")
}

// CR 118.12, CR 608.2h: sacrificing a snow Forest is the payment, and the
// Forest read as it last existed on the battlefield gives the Gorilla
// trample until end of turn.
func TestGargantuanGorillaSnowForestGivesTrample(t *testing.T) {
	g, me, gorilla, lands := gargantuanGorillaUpkeepSetup(t, "Basic Snow Land — Forest", "Basic Land — Forest")
	life := me.Life
	prompt := effectstest.PayUnlessFor(g, me.ID)
	if prompt == nil {
		t.Fatal("no upkeep prompt")
	}
	if err := g.ResolvePayUnlessWithCards(prompt.ID, me.ID, true, []uuid.UUID{lands[0]}); err != nil {
		t.Fatalf("sacrifice the snow Forest: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(gorilla) || g.Battlefield.Contains(lands[0]) || !g.Battlefield.Contains(lands[1]) || me.Life != life {
		t.Fatalf("gorilla=%v snow=%v forest=%v life=%d, want the Gorilla kept, only the snow Forest gone",
			g.Battlefield.Contains(gorilla), g.Battlefield.Contains(lands[0]), g.Battlefield.Contains(lands[1]), me.Life)
	}
	if !gargantuanGorillaHasTrample(g, gorilla) {
		t.Error("a sacrificed snow Forest did not give trample")
	}
}

// A Forest that is not snow pays, but gives no trample.
func TestGargantuanGorillaPlainForestGivesNoTrample(t *testing.T) {
	g, me, gorilla, lands := gargantuanGorillaUpkeepSetup(t, "Basic Snow Land — Forest", "Basic Land — Forest")
	life := me.Life
	prompt := effectstest.PayUnlessFor(g, me.ID)
	if prompt == nil {
		t.Fatal("no upkeep prompt")
	}
	if err := g.ResolvePayUnlessWithCards(prompt.ID, me.ID, true, []uuid.UUID{lands[1]}); err != nil {
		t.Fatalf("sacrifice the Forest: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(gorilla) || g.Battlefield.Contains(lands[1]) || me.Life != life {
		t.Fatal("the Gorilla or the life total changed on a paid upkeep")
	}
	if gargantuanGorillaHasTrample(g, gorilla) {
		t.Error("a non-snow Forest gave trample")
	}
}

// No Forest, a decline, or a pick that is not a Forest: the Gorilla is
// sacrificed and deals 7 damage to you.
func TestGargantuanGorillaNoForestSacrificesItAndDeals7(t *testing.T) {
	t.Run("no Forest", func(t *testing.T) {
		g, me, gorilla, _ := gargantuanGorillaUpkeepSetup(t, "Basic Snow Land — Island")
		life := me.Life
		if effectstest.PayUnlessFor(g, me.ID) != nil {
			effectstest.AnswerPayUnless(t, g, me.ID, false)
		}
		effectstest.PassPriorityAroundTable(t, g)
		g.RunStateChecksForTest()
		if g.Battlefield.Contains(gorilla) || !me.Graveyard.Contains(gorilla) || me.Life != life-7 {
			t.Errorf("gorilla=%v life=%d, want it sacrificed and life %d", g.Battlefield.Contains(gorilla), me.Life, life-7)
		}
	})
	t.Run("decline", func(t *testing.T) {
		g, me, gorilla, lands := gargantuanGorillaUpkeepSetup(t, "Basic Snow Land — Forest")
		life := me.Life
		prompt := effectstest.PayUnlessFor(g, me.ID)
		if prompt == nil {
			t.Fatal("no upkeep prompt")
		}
		// An Island is not a Forest: the pick is refused.
		island := effectstest.B12Push(g, me.ID, "Island", "Basic Land — Island", "", 0, 0)
		if err := g.ResolvePayUnlessWithCards(prompt.ID, me.ID, true, []uuid.UUID{island}); err == nil {
			t.Fatal("an Island paid the Forest sacrifice")
		}
		effectstest.AnswerPayUnless(t, g, me.ID, false)
		effectstest.PassPriorityAroundTable(t, g)
		g.RunStateChecksForTest()
		if g.Battlefield.Contains(gorilla) || !g.Battlefield.Contains(lands[0]) || !g.Battlefield.Contains(island) || me.Life != life-7 {
			t.Errorf("gorilla=%v forest=%v life=%d, want the Gorilla gone, the lands kept, life %d",
				g.Battlefield.Contains(gorilla), g.Battlefield.Contains(lands[0]), me.Life, life-7)
		}
	})
}

// {T}: mutual blows with another target creature; the Gorilla itself is
// not a legal target.
func TestGargantuanGorillaTradesBlowsWithAnotherCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	gorilla := effectstest.B12Push(g, me.ID, "Gargantuan Gorilla", "Creature — Ape", gargantuanGorillaOracle, 7, 7)
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Giant", 3, 7)
	if err := g.ActivateCatalogAbility(me.ID, gorilla, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(gorilla)}); err == nil {
		t.Fatal("the Gorilla targeted itself")
	}
	if err := g.ActivateCatalogAbility(me.ID, gorilla, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(victim)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if g.Battlefield.Contains(victim) {
		t.Error("the 3/7 took 7 and survived")
	}
	if !g.Battlefield.Contains(gorilla) {
		t.Error("the Gorilla died to 3 damage")
	}
	dmg := effectstest.DamageOn(t, g, gorilla)
	if dmg != 3 {
		t.Errorf("the Gorilla has %d damage, want 3", dmg)
	}
}
