package testsds

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const essenceOfAjaniOracle = "115e3d3a-1625-4cb7-b988-6addcbac6713"

func TestEssenceOfAjaniIsRegisteredAndWhole(t *testing.T) {
	spec, ok := effects.Lookup(essenceOfAjaniOracle)
	if !ok {
		t.Fatal("Essence of Ajani is not registered")
	}
	if spec.Name != "Essence of Ajani" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

func essenceCast(t *testing.T, g *game.Game, me *game.Player) uuid.UUID {
	t.Helper()
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Essence of Ajani", TypeLine: "Emblem", OracleID: essenceOfAjaniOracle, ManaCost: "{2}{W}", Owner: me.ID, Controller: me.ID})
	effectstest.AdvanceToMain(t, g)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast Essence of Ajani: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	return id
}

// It resolves into the command zone as its emblem, not into the
// graveyard, and then every spell its owner casts gains them 1 life.
func TestEssenceOfAjaniBecomesAnEmblemThatGainsLifeOnEachCast(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	id := essenceCast(t, g, me)
	if me.Graveyard.Contains(id) || g.Stack.Contains(id) {
		t.Fatal("Essence of Ajani went to the graveyard or stayed on the stack")
	}
	views := g.EmblemsForPlayer(me.ID)
	if len(views) != 1 || views[0].Label != "Essence of Ajani emblem" || views[0].InstanceID != id {
		t.Fatalf("emblems %+v, want the card itself as Essence of Ajani", views)
	}
	life := me.Life
	effectstest.CastCatalogSpell(t, g, "Test Sorcery", "Sorcery", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+1 {
		t.Errorf("life %d after casting a spell, want %d", me.Life, life+1)
	}
	if opp.Life != game.StartingLife {
		t.Errorf("an opponent's life changed to %d", opp.Life)
	}
}

// Without flash it can't be cast outside a main phase.
func TestEssenceOfAjaniIsCastAtSorcerySpeed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	if g.Turn.Step == game.StepPrecombatMain || g.Turn.Step == game.StepPostcombatMain {
		t.Fatalf("setup: already in a main phase")
	}
	id := effectstest.PushCatalogHandCard(me, "Essence of Ajani", "Emblem", essenceOfAjaniOracle)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err == nil {
		t.Error("Essence of Ajani was cast outside a main phase")
	}
}
