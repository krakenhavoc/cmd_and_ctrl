package protocol

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #8910: a looked-at card drawn by hand while the prompt is open drops off
// the prompt, and an exact top count never asks for more than is left.
func TestALookedAtCardDrawnByHandLeavesThePrompt(t *testing.T) {
	g := buildThreeSeatGame(t)
	me := g.Seats[0]
	var ids []uuid.UUID
	g.WithWriteLock(func() {
		for _, name := range []string{"Second", "First"} {
			id := uuid.New()
			me.Library.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: "Instant", Owner: me.ID, Controller: me.ID})
			ids = append([]uuid.UUID{id}, ids...)
		}
		if err := g.PutInLibraryInChosenOrderThenForEffect(game.PutInLibrarySpec{
			Chooser: me.ID, Cards: ids, From: game.ZoneLibrary,
			Placement: game.LibraryPlaceTopOrBottom, TopCount: 1,
		}); err != nil {
			t.Fatalf("queue: %v", err)
		}
	})
	kind := string(game.PendingChoicePutInLibrary)
	for left := 1; left >= 0; left-- {
		if err := g.DrawCard(me.ID); err != nil {
			t.Fatalf("DrawCard: %v", err)
		}
		mine := choiceFor(t, ViewOfGameFor(g, me.ID.String()), kind)
		if len(mine.Options) != left || mine.TopCount != left {
			t.Fatalf("%d options, top_count %d, want %d of each", len(mine.Options), mine.TopCount, left)
		}
		if left == 1 && mine.Options[0].Name != "Second" {
			t.Errorf("the prompt lists %q, want the card still there", mine.Options[0].Name)
		}
	}
}
