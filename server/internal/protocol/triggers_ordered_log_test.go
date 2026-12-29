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

// #10041: a Two-Headed Giant team's batch, which holds both teammates'
// triggers (CR 805.7), names both players. "Chose not to order" stays
// the player who was asked.
func TestTriggersOrderedNamesBothTeammates(t *testing.T) {
	g := buildActiveGame(t)
	me, mate := g.Seats[0], g.Seats[1]
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventTriggersOrdered, Actor: me.ID, Target: mate.ID, Amount: 2, Call: game.TriggersOrderedIndependent})
		g.EmitEvent(game.Event{Kind: game.EventTriggersOrdered, Actor: me.ID, Target: mate.ID, Amount: 3, Call: game.TriggersOrderedNever})
	})
	lines := logLinesOfKind(g, LogTriggersOrdered)
	if len(lines) != 2 {
		t.Fatalf("%d lines, want 2", len(lines))
	}
	both := me.Name + " and " + mate.Name
	want := []string{
		both + "'s 2 triggers went on the stack in the order they triggered: their order can't change the game (automatic)",
		both + "'s 3 triggers went on the stack in the order they triggered: " + me.Name + " chose not to order triggers (automatic)",
	}
	for i, l := range lines {
		if l.Text != want[i] {
			t.Errorf("line %d = %q, want %q", i, l.Text, want[i])
		}
	}
}
