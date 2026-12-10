package legal_test

import (
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// companion_old_test.go — S82 GAP10 seam S10-03: a companion with Old
// Companion is a cast from outside the game the enumerator offers its
// owner, at its own cost, and the engine accepts it.

const oldCompanionLegalOracle = "00000000-0000-0000-0000-00000000c004"

func TestEnumeratorOffersAnOldCompanionCastFromOutside(t *testing.T) {
	prev := game.CatalogOldCompanion
	game.CatalogOldCompanion = func(key string) bool { return key == oldCompanionLegalOracle }
	t.Cleanup(func() { game.CatalogOldCompanion = prev })
	g := game.NewGame()
	for i := 0; i < 2; i++ {
		deck := []game.Card{game.NewCommander(fmt.Sprintf("Commander %d", i), uuid.Nil)}
		for j := 0; j < 20; j++ {
			deck = append(deck, game.NewCard(fmt.Sprintf("Filler %d-%d", i, j), uuid.Nil))
		}
		c := game.NewCard(fmt.Sprintf("Old Companion %d", i), uuid.Nil)
		c.OracleID = oldCompanionLegalOracle
		c.TypeLine = "Legendary Creature — Beast Noble"
		c.ManaCost = "{2}"
		c.Power, c.Toughness = 3, 3
		c.IsCompanion = true
		deck = append(deck, c)
		if _, err := g.AddPlayer(fmt.Sprintf("Seat%d", i), deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.StartWithSource(nil); err != nil {
		t.Fatalf("Start: %v", err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	seat := g.Seats[g.Turn.ActiveSeat]
	clearHand(seat)
	advanceTo(t, g, game.StepPrecombatMain)
	card, ok := seat.CompanionCard()
	if !ok {
		t.Fatal("no companion waiting")
	}
	if got := castMovesFor(legal.EnumerateFor(g, seat.ID), card.InstanceID); len(got) != 0 {
		t.Fatalf("an unaffordable Old Companion cast was offered: %d moves", len(got))
	}
	mana(g, seat, 2)
	moves := legal.EnumerateFor(g, seat.ID)
	if got := castMovesFor(moves, card.InstanceID); len(got) == 0 {
		t.Fatalf("no Old Companion cast offered: %v", labels(moves))
	}
	dispatchAll(t, g, seat.ID, moves)
}
