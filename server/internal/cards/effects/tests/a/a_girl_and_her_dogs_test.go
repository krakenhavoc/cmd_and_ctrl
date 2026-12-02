package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const aGirlAndHerDogsOracle = "9dffded8-b11f-4460-97f0-f847dc92e41f"

func TestAGirlAndHerDogsIsRegisteredAndWhole(t *testing.T) {
	spec, ok := effects.Lookup(aGirlAndHerDogsOracle)
	if !ok || spec.Name != "A Girl and Her Dogs" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec = %+v, %v", spec, ok)
	}
}

// girlNameTheDog answers the open name prompt with `name`.
func girlNameTheDog(t *testing.T, g *game.Game, me *game.Player, name string) {
	t.Helper()
	p := effectstest.PendingOfKind(g, game.PendingChoiceCardName)
	if p == nil {
		t.Fatal("no prompt to name the Dog")
	}
	if p.Chooser != me.ID {
		t.Fatalf("the Dog is named by %v, want its controller", p.Chooser)
	}
	if err := g.ResolveCardNameChoice(p.ID, me.ID, name); err != nil {
		t.Fatalf("name the Dog: %v", err)
	}
}

func girlDogs(g *game.Game, me *game.Player) []game.Card {
	var out []game.Card
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.IsToken() && c.HasSubtype("Dog") {
			out = append(out, c)
		}
	}
	return out
}

// Entering, it makes a legendary 1/1 white Dog with the name its
// controller chooses.
func TestAGirlAndHerDogsMakesANamedLegendaryDogOnEntry(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.CastFromHandForTest(t, g, me, "A Girl and Her Dogs", "Creature — Human", "{4}{W}", aGirlAndHerDogsOracle, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	girlNameTheDog(t, g, me, "Rex")
	dogs := girlDogs(g, me)
	if len(dogs) != 1 {
		t.Fatalf("%d Dogs, want 1", len(dogs))
	}
	d := dogs[0]
	if d.Name != "Rex" || !d.HasSupertype("Legendary") || d.Power != 1 || d.Toughness != 1 {
		t.Errorf("the Dog is %q %s %d/%d, want a legendary 1/1 named Rex", d.Name, d.TypeLine, d.Power, d.Toughness)
	}
}

func girlCast(t *testing.T, g *game.Game, me *game.Player, name string) {
	t.Helper()
	effectstest.AdvanceToMain(t, g)
	effectstest.CastFromHandForTest(t, g, me, "A Girl and Her Dogs", "Creature — Human", "{4}{W}", aGirlAndHerDogsOracle, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	girlNameTheDog(t, g, me, name)
	g.RunStateChecksForTest()
}

func girlAskedLegendRule(g *game.Game, who uuid.UUID) bool {
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceLegendRule && c.Chooser == who {
			return true
		}
	}
	return false
}

// Two Dogs with different names are both kept; a second Dog with a name
// already taken is subject to the legend rule (CR 704.5j).
func TestAGirlAndHerDogsLegendRuleReadsTheChosenName(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	girlCast(t, g, me, "Rex")
	girlCast(t, g, me, "Fido")
	if n := len(girlDogs(g, me)); n != 2 || girlAskedLegendRule(g, me.ID) {
		t.Fatalf("%d Dogs named Rex and Fido (legend rule asked: %v), want 2 and no question", n, girlAskedLegendRule(g, me.ID))
	}
	girlCast(t, g, me, "Rex")
	if !girlAskedLegendRule(g, me.ID) {
		t.Error("two legendary Dogs named Rex: the legend rule was not applied")
	}
}

// At the beginning of your upkeep it makes another Dog.
func TestAGirlAndHerDogsMakesADogInYourUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	if g.Turn.ActiveSeat != 0 {
		t.Fatalf("setup: active seat %d, want 0", g.Turn.ActiveSeat)
	}
	effectstest.B12Push(g, me.ID, "A Girl and Her Dogs", "Creature — Human", aGirlAndHerDogsOracle, 3, 3)
	effectstest.AdvanceToMainOf(t, g, 1)
	effectstest.AdvanceToStepOf(t, g, 0, game.StepUpkeep)
	effectstest.PassPriorityAroundTable(t, g)
	girlNameTheDog(t, g, me, "Biscuit")
	if dogs := girlDogs(g, me); len(dogs) != 1 || dogs[0].Name != "Biscuit" {
		t.Errorf("Dogs %+v, want one named Biscuit", dogs)
	}
}

// Attacking, it gets +1/+1 for each legendary creature you control.
func TestAGirlAndHerDogsGrowsPerLegendaryCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	girl := effectstest.B12Push(g, me.ID, "A Girl and Her Dogs", "Creature — Human", aGirlAndHerDogsOracle, 3, 3)
	effectstest.B12Creature(g, me.ID, "Hero A", "Legendary Creature — Human", 1, 1)
	effectstest.B12Creature(g, me.ID, "Hero B", "Legendary Creature — Elf", 1, 1)
	effectstest.B12Creature(g, opp.ID, "Their Hero", "Legendary Creature — Human", 1, 1)
	effectstest.Pr7bAttack(t, g, opp.ID, girl)
	if p, tough := effectstest.EffectivePTOf(t, g, girl); p != 5 || tough != 5 {
		t.Errorf("attacking, it is %d/%d, want 5/5 (two legendary creatures you control)", p, tough)
	}
}
