package botarena

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestSetPlanechaseTurnsTheTableOptionOn is `boteval arena
// --planechase`: Config.Planechase sets the lobby's Planechase option, as
// a host's create-table form does, and off leaves the table's settings
// as every arena run before it had them.
func TestSetPlanechaseTurnsTheTableOptionOn(t *testing.T) {
	for _, on := range []bool{false, true} {
		g := game.NewGame()
		for _, name := range []string{"a", "b"} {
			if _, err := g.AddPlayer(name, []game.Card{game.NewCard("Forest", uuid.Nil)}); err != nil {
				t.Fatalf("AddPlayer: %v", err)
			}
		}
		if err := setPlanechase(g, on); err != nil {
			t.Fatalf("setPlanechase(%v): %v", on, err)
		}
		if g.Settings.Planechase != on {
			t.Errorf("setPlanechase(%v): Settings.Planechase = %v", on, g.Settings.Planechase)
		}
	}
	if err := setPlanechase(game.NewGame(), true); err == nil {
		t.Error("setPlanechase on a table with no seat: want an error")
	}
}

// TestSetArchenemyTurnsTheTableOptionOn is `boteval arena --archenemy`:
// Config.Archenemy sets the table's Archenemy option (ADR 0231) to the
// chair or game.ArchenemyRandom, and zero leaves the settings alone.
func TestSetArchenemyTurnsTheTableOptionOn(t *testing.T) {
	for _, v := range []int{0, 1, 2, game.ArchenemyRandom} {
		g := game.NewGame()
		for _, name := range []string{"a", "b"} {
			if _, err := g.AddPlayer(name, []game.Card{game.NewCard("Forest", uuid.Nil)}); err != nil {
				t.Fatalf("AddPlayer: %v", err)
			}
		}
		if err := setArchenemy(g, v); err != nil {
			t.Fatalf("setArchenemy(%d): %v", v, err)
		}
		if g.Settings.Archenemy != v {
			t.Errorf("setArchenemy(%d): Settings.Archenemy = %d", v, g.Settings.Archenemy)
		}
	}
	if err := setArchenemy(game.NewGame(), 1); err == nil {
		t.Error("setArchenemy on a table with no seat: want an error")
	}
}
