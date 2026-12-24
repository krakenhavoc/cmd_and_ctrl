package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_storm_test.go — #7790. A storm trigger whose
// spell was the turn's first copies nothing (CR 702.40a), and its count
// is fixed at the cast, so beside prowess or Young Pyromancer the batch
// goes on with no order prompt. With a spell cast before it the copies
// are real and the prompt stays.

func pushStormBoard(t *testing.T, g *game.Game, me *game.Player) (swiftspear uuid.UUID) {
	t.Helper()
	for _, c := range []struct{ name, typeLine string }{
		{"Monastery Swiftspear", "Creature — Human Monk"},
		{"Young Pyromancer", "Creature — Human Shaman"},
	} {
		o := effectstest.OracleByName(c.name)
		if o == "" {
			t.Fatalf("no catalog row for %s", c.name)
		}
		id := effectstest.PushCatalogPermanent(g, me.ID, c.name, c.typeLine, o, false)
		if c.name == "Monastery Swiftspear" {
			swiftspear = id
		}
	}
	return swiftspear
}

func castEmptyTheWarrens(t *testing.T, g *game.Game) {
	t.Helper()
	o := effectstest.OracleByName("Empty the Warrens")
	if o == "" {
		t.Fatal("no catalog row for Empty the Warrens")
	}
	effectstest.CastWithCost(t, g, "Empty the Warrens", "Sorcery", "{3}{R}", o)
}

// The turn's first spell: storm count 0, no prompt, two Goblins, one
// Elemental and one prowess pump.
func TestAFirstSpellStormDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	spear := pushStormBoard(t, g, me)

	castEmptyTheWarrens(t, g)
	effectstest.SettleWithoutPrompts(t, g)
	if got := effectstest.CountOnBattlefield(g, "Goblin", me.ID); got != 2 {
		t.Errorf("%d Goblins, want 2 (no copies)", got)
	}
	if got := effectstest.CountOnBattlefield(g, "Elemental", me.ID); got != 1 {
		t.Errorf("%d Elementals, want 1", got)
	}
	if p := effectstest.EffectivePower(t, g, spear); p != 2 {
		t.Errorf("Swiftspear: power %d, want 2", p)
	}
}

// A spell earlier in the turn: storm count 1, so the copy is real and
// the batch asks.
func TestAStormWithACountStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	pushStormBoard(t, g, me)

	effectstest.CastNoncreature(t, g)
	for i := 0; i < 40 && !effectstest.StackFullyEmpty(g); i++ {
		if effectstest.TriggerOrderPrompt(g) != nil {
			effectstest.AnswerTriggerOrderInOfferedOrder(t, g)
			continue
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	castEmptyTheWarrens(t, g)
	for i := 0; i < 4 && effectstest.TriggerOrderPrompt(g) == nil; i++ {
		_ = g.PassPriority()
	}
	if effectstest.TriggerOrderPrompt(g) == nil {
		t.Fatal("no trigger-order prompt for a storm count of 1 beside prowess and Young Pyromancer")
	}
}
