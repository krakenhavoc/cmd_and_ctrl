package aiseat_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// stolen_commander_cost_bot_test.go is #9470's board: on seat 0's turn the
// bot, at 33 life, controls seat 3's commander Chatterfang (New Blood) as its
// only Squirrel, and seat 0 controls Warkite Marauder, a 2/1 flier. The row
// "{B}, Sacrifice X Squirrels: Target creature gets +X/-X" would kill it at
// X=1 with Chatterfang itself as the cost.

func stolenChatterfangBoard(t *testing.T, squirrels int) (g *game.Game, me uuid.UUID) {
	t.Helper()
	g = giveUpTable(t, 9470)
	active, bot, owner := g.Seats[0], g.Seats[2], g.Seats[3]
	advanceToStep(t, g, game.StepPrecombatMain)
	chatterfang := giveUpPut(g, owner, game.Card{Name: "Chatterfang, Squirrel General", TypeLine: "Legendary Creature — Squirrel Warrior",
		ManaCost: "{2}{G}", Power: 3, Toughness: 3, Keywords: []string{"forestwalk"}, IsCommander: true, OracleID: "f15b3b76-d38a-48db-bb44-3296183c8641"})
	g.WithWriteLock(func() {
		g.GainControlForEffect(chatterfang, chatterfang, bot.ID, game.IndefiniteDuration(), "New Blood")
		bot.Life = 33
	})
	giveUpPut(g, active, game.Card{Name: "Warkite Marauder", TypeLine: "Creature — Human Pirate", ManaCost: "{1}{U}",
		Power: 2, Toughness: 1, Keywords: []string{"flying"}, OracleID: "8b566757-e5e4-4d47-b5ef-80ed7d853679"})
	// Seat 0 leads the table.
	for range 3 {
		giveUpPut(g, active, game.Card{Name: "Merfolk", TypeLine: "Creature — Merfolk", ManaCost: "{3}{U}", Power: 4, Toughness: 4})
	}
	for range squirrels {
		giveUpPut(g, bot, game.Card{Name: "Squirrel", TypeLine: "Token Creature — Squirrel", Power: 1, Toughness: 1})
	}
	for range 5 {
		giveUpPut(g, bot, game.Card{Name: "Swamp", TypeLine: "Basic Land — Swamp"})
	}
	for g.Turn.PriorityHolder != 2 {
		if err := g.PassPriority(); err != nil {
			t.Fatal(err)
		}
	}
	return g, bot.ID
}

func TestHeuristicKeepsAStolenCommanderFromASmallKill(t *testing.T) {
	g, me := stolenChatterfangBoard(t, 0)
	if m := giveUpDecide(t, g, heuristic.New(), me); m.Kind != legal.KindPass {
		t.Errorf("the bot took %q, want a pass", m.Label)
	}
	off := giveUpPolicy(func(c *heuristic.Config) { c.SacrificeCostKeepsEngines = false })
	if m := giveUpDecide(t, g, off, me); !strings.Contains(m.Label, "sacrificing Chatterfang, Squirrel General) targeting Warkite Marauder") {
		t.Errorf("switch off: the bot took %q, want Chatterfang for the Marauder; the test no longer shows #9470", m.Label)
	}
}
