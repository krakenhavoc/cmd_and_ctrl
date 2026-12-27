package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// #8910: with looked-at cards drawn by hand, a seat is still offered an
// answer, and every answer it is offered dispatches: with some of the cards
// left and with none.
func TestALookWhoseCardsWereDrawnByHandStillOffersAnswers(t *testing.T) {
	ask := map[string]func(*game.Game, uuid.UUID, []uuid.UUID) error{
		"scry": func(g *game.Game, me uuid.UUID, _ []uuid.UUID) error {
			g.ScryForEffect(me, uuid.Nil, 2)
			return nil
		},
		"exact top count": func(g *game.Game, me uuid.UUID, ids []uuid.UUID) error {
			return g.PutInLibraryInChosenOrderThenForEffect(game.PutInLibrarySpec{
				Chooser: me, Cards: ids, From: game.ZoneLibrary,
				Placement: game.LibraryPlaceTopOrBottom, TopCount: 1,
			})
		},
	}
	for name, open := range ask {
		for drawn := 1; drawn <= 2; drawn++ {
			g := newTable(t)
			// A draw by hand does nothing in the active seat's draw step.
			advanceTo(t, g, game.StepPrecombatMain)
			me := g.Seats[0]
			var ids []uuid.UUID
			for _, n := range []string{"B", "A"} {
				id := uuid.New()
				ids = append([]uuid.UUID{id}, ids...)
				me.Library.PushTop(game.Card{InstanceID: id, Name: n, TypeLine: "Instant", Owner: me.ID, Controller: me.ID})
			}
			g.WithWriteLock(func() {
				if err := open(g, me.ID, ids); err != nil {
					t.Fatalf("%s: %v", name, err)
				}
			})
			for range drawn {
				if err := g.DrawCard(me.ID); err != nil {
					t.Fatalf("DrawCard: %v", err)
				}
			}
			if !me.Hand.Contains(ids[drawn-1]) {
				t.Fatalf("%s: the looked-at card was not drawn", name)
			}
			moves := legal.EnumerateFor(g, me.ID)
			if len(moves) == 0 {
				t.Fatalf("%s, %d drawn: no answer offered", name, drawn)
			}
			dispatchAll(t, g, me.ID, moves)
		}
	}
}
