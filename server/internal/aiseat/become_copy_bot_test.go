package aiseat_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const botSunfrillImitatorOracle = "2f618a4a-8b76-4c87-baa7-fb6a17f6f51c"

// sunfrillCopies attacks with a Sunfrill Imitator beside #7315's three
// Dinosaurs, lets the bot answer its trigger, and returns the Imitator's
// power and toughness.
func sunfrillCopies(t *testing.T, pol aiseat.Policy) (int, int) {
	t.Helper()
	g := newSettledTable(t, 7315)
	advanceToStep(t, g, game.StepPrecombatMain)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := otherSeat(g, me)
	put := func(name, oracle, line string, p, tough int) uuid.UUID {
		c := game.Card{InstanceID: uuid.New(), Name: name, OracleID: oracle, TypeLine: line,
			Power: p, Toughness: tough, Owner: me.ID, Controller: me.ID}
		c.AddKnowersAll(seatIDs(g))
		g.Battlefield.PushTop(c)
		return c.InstanceID
	}
	// Bare bodies: the trigger under test is the Imitator's.
	put("Ripjaw Raptor", "", "Creature — Dinosaur", 4, 5)
	put("Pantlaza, Sun-Favored", "", "Legendary Creature — Dinosaur", 4, 4)
	put("Wakening Sun's Avatar", "", "Creature — Dinosaur Avatar", 7, 7)
	imitator := put("Sunfrill Imitator", botSunfrillImitatorOracle, "Creature — Dinosaur", 3, 3)
	advanceToStep(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(imitator, opp.ID); err != nil {
		t.Fatalf("attack: %v", err)
	}
	for range 12 {
		driveChoices(t, g, pol, me.ID, 4)
		if len(g.StackMeta) == 0 && len(g.PendingChoices) == 0 && g.Turn.Step != game.StepDeclareAttackers {
			break
		}
		if c := findCard(g, imitator); c != nil && c.Power != 3 {
			break
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass: %v", err)
		}
	}
	c := findCard(g, imitator)
	if c == nil {
		t.Fatal("the Imitator left the battlefield")
	}
	return c.Power, c.Toughness
}

func findCard(g *game.Game, id uuid.UUID) *game.Card {
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].InstanceID == id {
			return &g.Battlefield.Cards[i]
		}
	}
	return nil
}

func TestTheBotsSunfrillImitatorCopiesTheBestBody(t *testing.T) {
	if p, tough := sunfrillCopies(t, heuristic.New()); p != 7 || tough != 7 {
		t.Errorf("the Imitator became a %d/%d, want Wakening Sun's Avatar's 7/7", p, tough)
	}
	cfg := heuristic.DefaultConfig()
	cfg.PriceBecomeCopyPicks = false
	if p, tough := sunfrillCopies(t, heuristic.NewWithConfig(cfg)); p == 7 {
		t.Errorf("without PriceBecomeCopyPicks the Imitator still became a %d/%d: the test shows nothing", p, tough)
	}
}
