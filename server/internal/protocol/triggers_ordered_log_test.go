package protocol

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// triggers_ordered_log_test.go — #6697: the public line for a batch the
// game ordered itself.

func TestTriggersOrderedIsInTheLog(t *testing.T) {
	g := buildActiveGame(t)
	me := g.Seats[0]
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventTriggersOrdered, Actor: me.ID, Amount: 3, Call: game.TriggersOrderedIndependent})
		g.EmitEvent(game.Event{Kind: game.EventTriggersOrdered, Actor: me.ID, Amount: 2, Call: game.TriggersOrderedNever})
	})
	lines := logLinesOfKind(g, LogTriggersOrdered)
	if len(lines) != 2 {
		t.Fatalf("%d lines, want 2", len(lines))
	}
	name := me.Name
	want := []string{
		name + "'s 3 triggers went on the stack in the order they triggered: their order can't change the game (automatic)",
		name + "'s 2 triggers went on the stack in the order they triggered: " + name + " chose not to order triggers (automatic)",
	}
	for i, l := range lines {
		if l.Text != want[i] {
			t.Errorf("line %d = %q, want %q", i, l.Text, want[i])
		}
	}
}
