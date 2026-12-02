package testsex

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const flameKinWarScoutOracle = "b00171b4-d1be-47e9-9293-ea57092f196b"

func TestFlameKinWarScoutSacrificesItselfAndShootsTheNewcomer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	scout := effectstest.B12Push(g, me.ID, "Flame-Kin War Scout", "Creature — Elemental Scout", flameKinWarScoutOracle, 2, 4)
	g.WithWriteLock(func() { _ = g.CreateTokenForEffect(opp.ID, effects.TokenCard("3/3 green Beast"), 1) })
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(scout) || !me.Graveyard.Contains(scout) {
		t.Error("the Scout was not sacrificed")
	}
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Beast" {
			t.Errorf("the 3/3 Beast survived 4 damage")
		}
	}
}

func TestFlameKinWarScoutTriggersForYourOwnCreaturesToo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	scout := effectstest.B12Push(g, me.ID, "Flame-Kin War Scout", "Creature — Elemental Scout", flameKinWarScoutOracle, 2, 4)
	g.WithWriteLock(func() { _ = g.CreateTokenForEffect(me.ID, effects.TokenCard("3/3 green Beast"), 1) })
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(scout) {
		t.Error("the Scout stayed")
	}
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Beast" {
			t.Error("my own Beast survived the Scout's 4 damage")
		}
	}
}

// The Scout's own entering does not trigger it.
func TestFlameKinWarScoutDoesNotTriggerOnItsOwnEntry(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	scout := effectstest.DftABCast(t, g, me, game.Card{Name: "Flame-Kin War Scout", TypeLine: "Creature — Elemental Scout",
		OracleID: flameKinWarScoutOracle, Power: 2, Toughness: 4})
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(scout) {
		t.Error("the Scout was sacrificed by its own entry")
	}
}
