package testsm

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const magusOfTheJarOracle = "d547275a-bc31-4c05-9db3-27b5efe47bb1"

func TestMagusOfTheJarIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(magusOfTheJarOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("Magus of the Jar: %+v %v", spec, ok)
	}
}

// Sacrificing the Magus swaps every hand for seven new cards, and the end
// step discards them and brings the exiled hands back (the Memory Jar effect).
func TestMagusOfTheJarSwapsHandsThenReturnsThem(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	me := g.Seats[g.Turn.ActiveSeat]
	old := map[string][]string{}
	for _, p := range g.Seats {
		for _, c := range p.Hand.Cards {
			old[p.ID.String()] = append(old[p.ID.String()], c.InstanceID.String())
		}
	}
	magus := effectstest.PushCatalogPermanent(g, me.ID, "Magus of the Jar", "Creature — Human Wizard", magusOfTheJarOracle, false)
	if err := g.ActivateCatalogAbility(me.ID, magus, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if z := effectstest.ZoneOfCard(g, magus); z != game.ZoneGraveyard {
		t.Fatalf("Magus is in %v after its cost, want the graveyard", z)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats {
		if got := p.Hand.Size(); got != 7 {
			t.Errorf("%s holds %d cards, want seven", p.Name, got)
		}
		for _, id := range old[p.ID.String()] {
			for _, c := range p.Hand.Cards {
				if c.InstanceID.String() == id {
					t.Errorf("%s still holds an old card", p.Name)
				}
			}
		}
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats {
		if got := p.Hand.Size(); got != len(old[p.ID.String()]) {
			t.Errorf("%s holds %d cards at the end, want their %d exiled cards back", p.Name, got, len(old[p.ID.String()]))
		}
	}
}

func TestMagusOfTheJarCannotActivateWhileSummoningSick(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	me := g.Seats[g.Turn.ActiveSeat]
	magus := effectstest.PushCatalogPermanent(g, me.ID, "Magus of the Jar", "Creature — Human Wizard", magusOfTheJarOracle, true)
	if err := g.ActivateCatalogAbility(me.ID, magus, 0, game.ActivateAbilityParams{}); err == nil {
		t.Error("a summoning-sick Magus of the Jar activated its {T} ability")
	}
}
