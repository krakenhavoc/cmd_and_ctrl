package testss82v

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s8_30_simic_test.go — seam S8-30 (#6479): Simic, Value Engine compares
// this turn with each opponent's own last turn.

const s830Simic = "1810e9fb-4143-4919-8f39-843b40dd3715"

// s830SimicSecondTurn plays seat 0's first turn and every opponent's first
// turn (each draws in its draw step and plays no land), then puts Simic on
// seat 0's battlefield at the start of its second turn's main phase.
func s830SimicSecondTurn(t *testing.T) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Simic, Value Engine", "Legendary Creature — Vedalken Octopus Raccoon", s830Simic, false)
	return g, me
}

func s830SimicLandInHand(me *game.Player) uuid.UUID {
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Island", TypeLine: "Basic Land — Island", Owner: me.ID, Controller: me.ID})
	return id
}

func TestS830SimicRecordsEachPlayersOwnLastTurn(t *testing.T) {
	g, _ := s830SimicSecondTurn(t)
	g.WithWriteLock(func() {
		lands, draws, ok := g.LastTurnLandsAndDrawsForEffect(g.Seats[1].ID)
		if !ok || lands != 0 || draws != 1 {
			t.Errorf("seat 1's last turn: lands %d draws %d ok %v, want 0, 1, true", lands, draws, ok)
		}
	})
}

func TestS830SimicDrawsWhenMoreLandsEnteredButPutsNoLandWithoutMoreDraws(t *testing.T) {
	g, me := s830SimicSecondTurn(t)
	effectstest.PlayLandFromHand(t, g, "Forest", "")
	s830SimicLandInHand(me)
	before := me.Hand.Size()
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != before+1 {
		t.Errorf("hand %d, want %d (one card drawn)", me.Hand.Size(), before+1)
	}
	if effectstest.ChooseCardsChoiceFor(g, me.ID) != nil {
		t.Error("asked to put a land though you drew no more than an opponent did")
	}
}

func TestS830SimicPutsALandWhenYouAlsoDrewMore(t *testing.T) {
	g, me := s830SimicSecondTurn(t)
	effectstest.PlayLandFromHand(t, g, "Forest", "")
	g.WithWriteLock(func() {
		if err := g.DrawNForEffect(me.ID, 1); err != nil {
			t.Fatal(err)
		}
	})
	island := s830SimicLandInHand(me)
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, island)
	effectstest.PassPriorityAroundTable(t, g)
	if !effects.OnBattlefield(g, island) {
		t.Error("the land was not put onto the battlefield")
	}
}

func TestS830SimicDoesNotTriggerWithoutMoreLands(t *testing.T) {
	g, me := s830SimicSecondTurn(t)
	before := me.Hand.Size()
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != before {
		t.Errorf("hand %d, want %d: no land entered, so no trigger", me.Hand.Size(), before)
	}
}

func TestS830SimicOnTheFirstTurnHasNoOpponentLastTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Simic, Value Engine", "Legendary Creature — Vedalken Octopus Raccoon", s830Simic, false)
	effectstest.PlayLandFromHand(t, g, "Forest", "")
	before := me.Hand.Size()
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != before {
		t.Error("Simic drew though no opponent has taken a turn")
	}
}
