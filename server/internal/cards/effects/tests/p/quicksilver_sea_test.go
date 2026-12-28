package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

var quicksilverSea = effectstest.PlaneFixture{Oracle: "53517dbf-7b32-423a-af76-afd39b876a1a", Name: "Quicksilver Sea", TypeLine: "Plane — Mirrodin"}

func TestQuicksilverSeaIsRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, quicksilverSea)
}

// quicksilverTop puts `c` on top of the active player's library in the
// planar controller's main phase and rolls chaos.
func quicksilverTop(t *testing.T, c game.Card) (*game.Game, *game.Player) {
	t.Helper()
	g, _ := effectstest.NewPlaneGame(t, quicksilverSea)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	c.Owner, c.Controller = me.ID, me.ID
	g.WithWriteLock(func() { me.Library.PushTop(c) })
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	return g, me
}

func TestQuicksilverSeaChaosCastsTheTopCardFree(t *testing.T) {
	bears := game.Card{InstanceID: uuid.New(), Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}",
		OracleID: effectstest.SocB7GrizzlyBearsOracle, Power: 2, Toughness: 2}
	g, me := quicksilverTop(t, bears)
	effectstest.MustResolutionCastOffer(t, g, me.ID, game.MayCastKeywordFreeCast, bears.InstanceID)
	if err := effectstest.CastThroughResolutionCast(t, g, me.ID, bears.InstanceID, game.CastSpellParams{}); err != nil {
		t.Fatalf("the free cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(bears.InstanceID) {
		t.Error("the cast creature is not on the battlefield")
	}
}

func TestQuicksilverSeaChaosDeclinedLeavesTheCardOnTop(t *testing.T) {
	bears := game.Card{InstanceID: uuid.New(), Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}",
		OracleID: effectstest.SocB7GrizzlyBearsOracle, Power: 2, Toughness: 2}
	g, me := quicksilverTop(t, bears)
	effectstest.DeclineResolutionCast(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	top := me.Library.Cards[len(me.Library.Cards)-1]
	if top.InstanceID != bears.InstanceID {
		t.Errorf("the top card is %s, want the declined card still on top", top.Name)
	}
}

func TestQuicksilverSeaChaosPlaysARevealedLand(t *testing.T) {
	forest := game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest"}
	g, me := quicksilverTop(t, forest)
	effectstest.AnswerMayCastPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	found := false
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Forest" && c.Controller == me.ID {
			found = true
		}
	}
	if !found {
		t.Fatal("the land was not played")
	}
}
