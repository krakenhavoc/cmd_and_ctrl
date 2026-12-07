package testsi

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const knightOfLostCausesOracle = "9416bfc9-53bf-4213-b6f2-bcdbb5762ad4"

func knightTable(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	knight := effectstest.B12Push(g, me.ID, "Knight of Lost Causes", "Creature — Human Knight", knightOfLostCausesOracle, 2, 2)
	return g, me, opp, knight
}

func knightSize(t *testing.T, g *game.Game, knight uuid.UUID) (int, int, bool) {
	t.Helper()
	return effectstest.EffectivePower(t, g, knight), effectstest.EffectiveToughness(t, g, knight), effectstest.HasKeywordOnBattlefield(t, g, knight, "indestructible")
}

func TestKnightOfLostCausesIsATwoTwoWhenEven(t *testing.T) {
	g, _, _, knight := knightTable(t)
	if p, tough, ind := knightSize(t, g, knight); p != 2 || tough != 2 || ind {
		t.Errorf("even table: %d/%d indestructible %v, want 2/2 without", p, tough, ind)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, knight, "vigilance") {
		t.Error("no vigilance")
	}
}

// A moment ten life behind is enough for the rest of the turn, even after
// the life is regained, and the latch ends with the turn.
func TestKnightOfLostCausesRemembersTenLifeBehindForTheTurn(t *testing.T) {
	g, me, opp, knight := knightTable(t)
	g.WithWriteLock(func() {
		_ = g.ChangePlayerLifeForEffect(uuid.Nil, opp.ID, 10)
		_ = g.ChangePlayerLifeForEffect(uuid.Nil, opp.ID, -10)
	})
	if p, tough, ind := knightSize(t, g, knight); p != 5 || tough != 5 || !ind {
		t.Errorf("after being 10 behind: %d/%d indestructible %v, want 5/5 with", p, tough, ind)
	}
	effectstest.PassTurnsTo(t, g, 1)
	if p, tough, ind := knightSize(t, g, knight); p != 2 || tough != 2 || ind {
		t.Errorf("next turn, even again: %d/%d indestructible %v, want 2/2 without", p, tough, ind)
	}
	_ = me
}

func TestKnightOfLostCausesCountsCreaturesAndCards(t *testing.T) {
	g, _, opp, knight := knightTable(t)
	for i := 0; i < 2; i++ {
		effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	}
	g.WithWriteLock(func() { g.EmitEvent(game.Event{Kind: game.EventChangeLife, Target: opp.ID}) })
	if p, _, _ := knightSize(t, g, knight); p != 2 {
		t.Fatalf("two creatures behind (one of them the Knight's own side has): power %d, want 2", p)
	}
	effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() { g.EmitEvent(game.Event{Kind: game.EventChangeLife, Target: opp.ID}) })
	if p, _, _ := knightSize(t, g, knight); p != 5 {
		t.Errorf("three more creatures: power %d, want 5", p)
	}

	g2, me2, opp2, knight2 := knightTable(t)
	for opp2.Hand.Size()-me2.Hand.Size() < 3 {
		effectstest.PushCatalogHandCard(opp2, "Card", "Instant", "")
	}
	g2.WithWriteLock(func() { g2.EmitEvent(game.Event{Kind: game.EventChangeLife, Target: opp2.ID}) })
	if p, _, _ := knightSize(t, g2, knight2); p != 5 {
		t.Errorf("three more cards in hand: power %d, want 5", p)
	}
}

// Ahead does not count: the comparison is the opponent's lead over you.
func TestKnightOfLostCausesIgnoresBeingAhead(t *testing.T) {
	g, me, _, knight := knightTable(t)
	me.Life += 20
	g.WithWriteLock(func() { g.EmitEvent(game.Event{Kind: game.EventChangeLife, Target: me.ID}) })
	if p, _, _ := knightSize(t, g, knight); p != 2 {
		t.Errorf("20 life ahead: power %d, want 2", p)
	}
}
