package testsl

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// liliana_team_8747_test.go pins #8747 (judged108, Emperor seed 10800501,
// round 11). effects.OpponentsInTurnOrder walked every other living seat,
// so Liliana, Dreadhorde General's −9, "Each opponent chooses a permanent
// they control of each permanent type and sacrifices the rest", made the
// controller's teammate sacrifice 34 permanents. CR 102.3: a teammate is
// not an opponent. The "each player" cards walk OtherPlayersInTurnOrder,
// which still includes the teammate.

// teamTable8747 is a started four-seat table, Two-Headed Giant when teams
// is set, in seat 0's precombat main phase.
func teamTable8747(t *testing.T, teams bool) *game.Game {
	t.Helper()
	g := game.NewGame()
	for i := 0; i < 4; i++ {
		deck := make([]game.Card, 20)
		for j := range deck {
			deck[j] = game.NewCard("basic-filler", uuid.Nil)
		}
		if _, err := g.AddPlayer(string(rune('A'+i)), deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if teams {
		on := true
		if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{TwoHeadedGiant: &on}); err != nil {
			t.Fatalf("UpdateSettings: %v", err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(11, 22))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	if g.Turn.ActiveSeat != 0 {
		t.Fatalf("setup: seat %d starts, want 0", g.Turn.ActiveSeat)
	}
	effectstest.AdvanceToMainOf(t, g, 0)
	return g
}

func seatIDs8747(g *game.Game, idx ...int) []uuid.UUID {
	var out []uuid.UUID
	for _, i := range idx {
		out = append(out, g.Seats[i].ID)
	}
	return out
}

func TestOpponentsInTurnOrderLeavesOutTheTeammate(t *testing.T) {
	g := teamTable8747(t, true)
	me := g.Seats[0].ID
	if !g.AreTeammates(me, g.Seats[1].ID) {
		t.Fatal("setup: seat 1 is not seat 0's teammate")
	}
	var opps, others []uuid.UUID
	g.WithWriteLock(func() {
		opps = effects.OpponentsInTurnOrder(g, me)
		others = effects.OtherPlayersInTurnOrder(g, me)
	})
	if want := seatIDs8747(g, 2, 3); !slices.Equal(opps, want) {
		t.Errorf("2HG: OpponentsInTurnOrder = %v, want the other team %v", opps, want)
	}
	if want := seatIDs8747(g, 1, 2, 3); !slices.Equal(others, want) {
		t.Errorf("2HG: OtherPlayersInTurnOrder = %v, want every other seat %v", others, want)
	}

	// Guard: at a free-for-all table every other seat is an opponent.
	ffa := teamTable8747(t, false)
	ffa.WithWriteLock(func() {
		opps = effects.OpponentsInTurnOrder(ffa, ffa.Seats[0].ID)
		others = effects.OtherPlayersInTurnOrder(ffa, ffa.Seats[0].ID)
	})
	if want := seatIDs8747(ffa, 1, 2, 3); !slices.Equal(opps, want) || !slices.Equal(others, want) {
		t.Errorf("free-for-all: opponents %v, others %v, want both %v", opps, others, want)
	}
}

// TestLilianaMinusNineSparesTheTeammate activates the −9 at a 2HG table.
// The teammate holds two creatures and is not asked; the other team's
// seat with two creatures keeps one.
func TestLilianaMinusNineSparesTheTeammate(t *testing.T) {
	g := teamTable8747(t, true)
	s := g.Seats
	liliana := effectstest.PushWalkerForTest(g, s[0].ID, "Liliana, Dreadhorde General", effectstest.WrLilianaDGOracle, 9)
	mateA := effectstest.PushVanillaCreature(g, s[1].ID, "Teammate's Bear", 2, 2)
	mateB := effectstest.PushVanillaCreature(g, s[1].ID, "Teammate's Ogre", 3, 3)
	oppA := effectstest.PushVanillaCreature(g, s[2].ID, "Opponent's Bear", 2, 2)
	oppB := effectstest.PushVanillaCreature(g, s[2].ID, "Opponent's Ogre", 3, 3)
	if err := g.ActivateCatalogAbility(s[0].ID, liliana, 2, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate Liliana −9: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.LatestChooseCardsFor(g, s[1].ID); p != nil {
		t.Fatalf("the teammate was asked to choose for Liliana's −9 (%s)", p.Reason)
	}
	if effectstest.LatestChooseCardsFor(g, s[2].ID) == nil {
		t.Fatal("the opponent with two creatures was not asked")
	}
	effectstest.AnswerChooseCards(t, g, s[2].ID, oppB)
	for _, id := range []uuid.UUID{mateA, mateB} {
		if !g.Battlefield.Contains(id) {
			t.Errorf("the teammate's creature %v was sacrificed", id)
		}
	}
	if g.Battlefield.Contains(oppA) || !g.Battlefield.Contains(oppB) {
		t.Error("the opponent did not keep exactly the creature it chose")
	}
}
