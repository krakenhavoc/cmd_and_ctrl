package protocol

import (
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #7184: a search_library prompt says where the card goes (search_dest)
// and whether the search itself puts it onto the battlefield tapped
// (search_enters_tapped), so a searcher can tell a land it may use this
// turn from one it may not. Both are printed on the card, so every seat
// sees them.
func TestSearchPromptSaysWhereTheCardGoes(t *testing.T) {
	for _, tc := range []struct {
		name       string
		spec       game.SearchLibrarySpec
		wantDest   string
		wantTapped bool
	}{
		{"to the hand", game.SearchLibrarySpec{Dest: game.ZoneHand}, "hand", false},
		{"onto the battlefield tapped", game.SearchLibrarySpec{Dest: game.ZoneBattlefield, TappedOnEntry: true}, "battlefield", true},
		{"onto the battlefield", game.SearchLibrarySpec{Dest: game.ZoneBattlefield}, "battlefield", false},
		{"to the battlefield only if a Forest", game.SearchLibrarySpec{Dest: game.ZoneHand, OntoBattlefieldIfSubtype: "Forest"}, "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := game.NewGame()
			for i := 0; i < 2; i++ {
				deck := make([]game.Card, 10)
				for j := range deck {
					deck[j] = game.NewCard("filler", uuid.Nil)
				}
				if _, err := g.AddPlayer(string(rune('A'+i)), deck); err != nil {
					t.Fatalf("AddPlayer %d: %v", i, err)
				}
			}
			if err := g.Start(rand.New(rand.NewPCG(5, 6))); err != nil {
				t.Fatalf("Start: %v", err)
			}
			for _, p := range g.Seats {
				if err := g.KeepHand(p.ID); err != nil {
					t.Fatalf("KeepHand: %v", err)
				}
			}
			me, them := g.Seats[0], g.Seats[1]
			me.Library.Cards = nil
			for i := 0; i < 2; i++ {
				me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
			}
			spec := tc.spec
			spec.Player, spec.Limit = me.ID, 1
			spec.Pred = func(c game.Card) bool { return c.Name == "Forest" }
			g.WithWriteLock(func() { _ = g.SearchLibraryThenForEffect(spec) })
			for _, seat := range []*game.Player{me, them} {
				v := FilterViewFor(ViewOfGame(g), seat.ID.String())
				if len(v.PendingChoices) != 1 {
					t.Fatalf("%d choices, want 1", len(v.PendingChoices))
				}
				pc := v.PendingChoices[0]
				if pc.SearchDest != tc.wantDest || pc.SearchEntersTapped != tc.wantTapped {
					t.Errorf("seat %s: search_dest %q, search_enters_tapped %v; want %q, %v",
						seat.Name, pc.SearchDest, pc.SearchEntersTapped, tc.wantDest, tc.wantTapped)
				}
			}
		})
	}
}
