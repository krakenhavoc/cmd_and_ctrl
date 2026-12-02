package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const processingPlantOracle = "d48c87ee-8bc0-4a50-b38f-5653e491c66c"

// processingPlantTable plays Processing Plant with one card the second seat
// owns in exile (when `exiled`) and a known top card on every opponent's
// library; it returns the land, the exiled card and the library tops.
func processingPlantTable(t *testing.T, exiled bool) (*game.Game, uuid.UUID, uuid.UUID, map[uuid.UUID]uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	var ex uuid.UUID
	if exiled {
		ex = uuid.New()
		g.Exile.PushTop(game.Card{InstanceID: ex, Name: "Exiled Card", TypeLine: "Creature — Bear", Owner: opp.ID, Controller: opp.ID})
	}
	tops := map[uuid.UUID]uuid.UUID{}
	for _, p := range g.Seats {
		id := uuid.New()
		p.Library.PushTop(game.Card{InstanceID: id, Name: "Top Card", TypeLine: "Sorcery", Owner: p.ID, Controller: p.ID})
		tops[p.ID] = id
	}
	land := effectstest.B31PlayLand(t, g, "Processing Plant", "Land — Ulamog's Power-Plant", processingPlantOracle)
	if !effectstest.B31Tapped(t, g, land) {
		t.Fatal("Processing Plant did not enter tapped")
	}
	effectstest.PassPriorityAroundTable(t, g)
	_ = me
	return g, land, ex, tops
}

func processingPlantExiledTops(g *game.Game, tops map[uuid.UUID]uuid.UUID) (n int, mine bool) {
	for owner, id := range tops {
		if g.Exile.Contains(id) {
			if owner == g.Seats[0].ID {
				mine = true
			}
			n++
		}
	}
	return n, mine
}

func TestProcessingPlantProcessesAndUntaps(t *testing.T) {
	g, land, ex, tops := processingPlantTable(t, true)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AnswerMayChoice(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	prompt := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if prompt == nil {
		t.Fatal("no prompt for the exiled card")
	}
	if err := g.ResolveChooseCards(prompt.ID, me.ID, []uuid.UUID{ex}); err != nil {
		t.Fatalf("ResolveChooseCards: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !opp.Graveyard.Contains(ex) {
		t.Error("the exiled card did not go to its owner's graveyard")
	}
	if effectstest.B31Tapped(t, g, land) {
		t.Error("Processing Plant stayed tapped after processing")
	}
	if n, _ := processingPlantExiledTops(g, tops); n != 0 {
		t.Errorf("exiled %d library tops after processing, want none", n)
	}
}

func TestProcessingPlantDeclinedExilesEachOpponentsTopCard(t *testing.T) {
	g, land, ex, tops := processingPlantTable(t, true)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AnswerMayChoice(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Graveyard.Contains(ex) || !g.Exile.Contains(ex) {
		t.Error("declined, yet the exiled card moved")
	}
	if !effectstest.B31Tapped(t, g, land) {
		t.Error("declined, yet Processing Plant untapped")
	}
	n, mine := processingPlantExiledTops(g, tops)
	if n != len(g.Seats)-1 || mine {
		t.Errorf("exiled %d library tops (mine %v), want one from each opponent and none of mine", n, mine)
	}
}

func TestProcessingPlantWithNothingToProcessExilesEachOpponentsTopCard(t *testing.T) {
	g, land, _, tops := processingPlantTable(t, false)
	me := g.Seats[0]
	if effectstest.LatestConfirmFor(g, me.ID) != nil {
		t.Error("asked to process with no card an opponent owns in exile")
	}
	if !effectstest.B31Tapped(t, g, land) {
		t.Error("Processing Plant untapped with nothing processed")
	}
	n, mine := processingPlantExiledTops(g, tops)
	if n != len(g.Seats)-1 || mine {
		t.Errorf("exiled %d library tops (mine %v), want one from each opponent and none of mine", n, mine)
	}
}

func TestProcessingPlantIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(processingPlantOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 || len(spec.ManaAbilities) != 1 {
		t.Fatalf("Processing Plant: %+v", spec)
	}
	entries, err := game.ParseProducedMana(spec.ManaAbilities[0].Produced)
	if err != nil || len(entries) != 1 || len(entries[0].Options) != 4 {
		t.Fatalf("mana ability %q: %v %v", spec.ManaAbilities[0].Produced, entries, err)
	}
}
