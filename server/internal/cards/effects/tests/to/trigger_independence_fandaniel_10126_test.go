package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_fandaniel_10126_test.go — #10126 (trig193):
// Fandaniel, Telophoroi Ascian's end step ("each opponent may sacrifice a
// nontoken creature of their choice. Each opponent who doesn't loses 2 life
// for each instant and sorcery card in your graveyard") was a closure, so
// trig161's audit batches (FFA 161172 T7, T8) asked "can't yet compare
// Fandaniel's trigger". It is now FootprintOpponentsSacrificeNontokenOrLose.
// Beside an end-step token maker it doesn't ask: a token can't be chosen,
// and making one changes no graveyard and no life total.

func TestFandanielDeclaresItsEndStep10126(t *testing.T) {
	rows := game.CatalogTriggers(effectstest.OracleByName("Fandaniel, Telophoroi Ascian"))
	var found bool
	for _, r := range rows {
		if len(r.Footprint) == 1 && r.Footprint[0].Kind == game.FootprintOpponentsSacrificeNontokenOrLose && r.Footprint[0].N == 2 {
			found = true
		}
	}
	if !found {
		t.Fatalf("no Fandaniel row declares one %s step of 2", game.FootprintOpponentsSacrificeNontokenOrLose)
	}
}

// t193FandanielTable is my end step with Fandaniel, two instant and sorcery
// cards in my graveyard, Murmuration with two spells cast this turn, and a
// Bear for the next seat. monarch makes me the monarch, whose draw joins
// the batch.
func t193FandanielTable(t *testing.T, monarch bool) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.FandanielGame(t, 2)
	me := g.Seats[0]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
		for i := 0; i < 3; i++ {
			effectstest.B02TopOfLibrary(p, "Library Card", "Creature — Bear")
		}
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Murmuration", "Enchantment", t72MurmurationOracle, false)
	bear := effectstest.PushVanillaCreature(g, g.Seats[1].ID, "Their Bear", 2, 2)
	g.SpellsCastThisTurn = map[uuid.UUID]game.CastTally{me.ID: {Total: 2}}
	if monarch {
		g.Monarch = me.ID
	} else {
		g.Monarch = uuid.Nil
	}
	effectstest.AdvanceToEndStepOf(t, g, 0)
	return g, me, bear
}

// Fandaniel beside Murmuration's Storm Crows: no order prompt. On develop it
// asked "can't yet compare Fandaniel, Telophoroi Ascian's trigger". The
// next seat sacrifices its Bear, the others lose 2 for each of the two
// cards, and the Crows are made.
func TestFandanielBesideAnEndStepTokenMakerDoesNotAsk10126(t *testing.T) {
	g, me, bear := t193FandanielTable(t, false)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	opp := g.Seats[1]
	for i := 0; i < 8 && effectstest.LatestOptionPickFor(g, opp.ID) == nil && !effectstest.StackFullyEmpty(g); i++ {
		effectstest.PassPriorityAroundTable(t, g)
	}
	effectstest.AnswerOptionPick(t, g, opp.ID, 1)
	effectstest.AnswerChooseCards(t, g, opp.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bear) {
		t.Error("the Bear wasn't sacrificed")
	}
	if opp.Life != me.Life {
		t.Errorf("the seat that sacrificed lost life: %d", opp.Life)
	}
	for i := 2; i < len(g.Seats); i++ {
		if got := g.Seats[i].Life; got != me.Life-4 {
			t.Errorf("seat %d life %d, want %d", i, got, me.Life-4)
		}
	}
	if got := effectstest.CountOnBattlefield(g, "Storm Crow", me.ID); got != 2 {
		t.Errorf("%d Storm Crows, want 2", got)
	}
}

// With the monarch's draw in the batch the order still shows: the draw
// shows a hidden card before the opponents decide (#7821's rule).
func TestFandanielBesideTheMonarchsDrawStillAsks10126(t *testing.T) {
	g, _, _ := t193FandanielTable(t, true)
	ch := effectstest.SettleUntilOrderPrompt(t, g)
	if ch == nil {
		t.Fatal("Fandaniel beside the monarch's draw didn't ask")
	}
	if !strings.Contains(ch.TriggerOrderWhy, "decided as it resolves") {
		t.Errorf("why %q, want the decision sentence", ch.TriggerOrderWhy)
	}
}
