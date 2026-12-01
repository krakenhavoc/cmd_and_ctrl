package protocol

import (
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	_ "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects" // Sovereign's Realm
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// conspiracy_ability_view_test.go — ADR 0227's 2026-11-30 amendment: a
// face-up conspiracy's activated ability (Sovereign's Realm's "Exile a card
// from your hand: …", CR 315.5) rides its `zone_abilities` to its owner
// alone. Its exile options name cards in the owner's hand, so no other seat
// may see the row.
func TestAConspiracysAbilityRowsReachItsOwnerAlone(t *testing.T) {
	g := game.NewGame()
	for i := range 2 {
		deck := make([]game.Card, 20)
		for j := range deck {
			deck[j] = game.NewCard("Filler", uuid.Nil)
		}
		if i == 0 {
			deck = append(deck, game.Card{InstanceID: uuid.New(), Name: "Sovereign's Realm", TypeLine: "Conspiracy",
				OracleID: "c100a597-8186-4b07-b34a-e1eca2146838", IsSideboard: true})
		}
		if _, err := g.AddPlayer(string(rune('A'+i)), deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(1, 2))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	me, opp := g.Seats[0], g.Seats[1]
	v := ViewOfGame(g)
	rows := func(viewer uuid.UUID) int {
		for _, p := range FilterViewFor(v, viewer.String()).Seats {
			if p.ID == me.ID.String() && len(p.Conspiracies) == 1 {
				return len(p.Conspiracies[0].ZoneAbilities)
			}
		}
		t.Fatal("the conspiracy is not on the seat")
		return 0
	}
	if n := rows(me.ID); n != 1 {
		t.Errorf("the owner sees %d ability rows, want 1", n)
	}
	if n := rows(opp.ID); n != 0 {
		t.Errorf("an opponent sees %d ability rows, want 0", n)
	}
}
