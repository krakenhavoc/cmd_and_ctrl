package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_attacking_tokens_8537_test.go — #8537: Combat
// Calligrapher's "that attacking player creates a tapped 2/1 … Inkling
// … that's attacking that opponent" and Soaring Lightbringer's "create a
// 1/1 white Glimmer … tapped and attacking that player" were closures, so
// a batch of them asked "The game can't yet compare Combat Calligrapher's
// trigger with the others" (trig80's seeds 8080100 t8, 8080106 t6).

const (
	t82CalligrapherOracle = "ee7ebbc1-2f9e-4867-a522-424869b6d772"
	t82LightbringerOracle = "65ea7eb1-751b-4ecd-83cb-e9b6015ec194"
	t82WingmateRocOracle  = "5badc2e8-a7d6-48c7-b594-65db953d9d57"
)

// t82Attack has seat 0 attack each defender with a fresh 2/2 (and with
// the extra attackers given), after setup has placed the board, and
// returns the trigger-order prompt the chooser is asked, if any.
func t82Attack(t *testing.T, g *game.Game, chooser *game.Player, defenders []uuid.UUID, extra ...uuid.UUID) *game.PendingChoice {
	t.Helper()
	me := g.Seats[0]
	chooser.TriggerOrder = game.TriggerOrderWhenItMatters
	var attackers []uuid.UUID
	for range defenders {
		attackers = append(attackers, effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2))
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	for i, def := range defenders {
		if err := g.DeclareAttacker(attackers[i], def); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
	}
	for _, id := range extra {
		if err := g.DeclareAttacker(id, defenders[0]); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
	}
	effectstest.LockInAttacks(t, g)
	return effectstest.TriggerOrderPromptFor(g, chooser.ID)
}

// Seat 0 attacks seats 2 and 3, both opponents of seat 1's Calligrapher:
// two Inklings for seat 0, one attacking each, in either order. (Two
// items of one row were already read as interchangeable; this guards the
// tokens' controller and attack.)
func TestCalligraphersOwnBatchDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	if len(g.Seats) < 4 {
		t.Skip("needs four seats")
	}
	effectstest.AdvanceToMain(t, g)
	me, owner := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, owner.ID, "Combat Calligrapher", "Creature — Bird Cleric", t82CalligrapherOracle, 3, 3)
	if ch := t82Attack(t, g, owner, []uuid.UUID{g.Seats[2].ID, g.Seats[3].ID}); ch != nil {
		t.Fatalf("two Calligrapher triggers asked: %q", ch.TriggerOrderWhy)
	}
	for range 3 {
		effectstest.PassPriorityAroundTable(t, g)
	}
	inklings := map[uuid.UUID]int{}
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() && c.HasSubtypeWord("Inkling") {
			if c.Controller != me.ID || !c.Tapped {
				t.Errorf("an Inkling under %v tapped=%v, want the attacking player's and tapped", c.Controller, c.Tapped)
			}
			inklings[c.AttackingTarget]++
		}
	}
	if inklings[g.Seats[2].ID] != 1 || inklings[g.Seats[3].ID] != 1 {
		t.Errorf("Inklings attacking %v, want one at each of seats 2 and 3", inklings)
	}
}

// My Calligrapher and Soaring Lightbringer, as I attack one opponent:
// an Inkling and a Glimmer, in either order.
func TestCalligrapherBesideLightbringerDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Combat Calligrapher", "Creature — Bird Cleric", t82CalligrapherOracle, 3, 3)
	effectstest.B12Push(g, me.ID, "Soaring Lightbringer", "Enchantment Creature — Bird Glimmer", t82LightbringerOracle, 4, 5)
	if ch := t82Attack(t, g, me, []uuid.UUID{opp.ID}); ch != nil {
		t.Fatalf("Calligrapher beside Lightbringer asked: %q", ch.TriggerOrderWhy)
	}
	for range 3 {
		effectstest.PassPriorityAroundTable(t, g)
	}
	attacking := 0
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() && c.Controller == me.ID && c.AttackingTarget == opp.ID && c.Tapped {
			attacking++
		}
	}
	if attacking != 2 {
		t.Errorf("%d tapped tokens attacking the opponent, want an Inkling and a Glimmer", attacking)
	}
}

// Wingmate Roc counts the attacking creatures as it resolves, which the
// tokens join: the batch still asks.
func TestAttackingTokensStillAskBesideWingmateRoc(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Soaring Lightbringer", "Enchantment Creature — Bird Glimmer", t82LightbringerOracle, 4, 5)
	roc := effectstest.B12Push(g, me.ID, "Wingmate Roc", "Creature — Bird", t82WingmateRocOracle, 3, 4)
	if ch := t82Attack(t, g, me, []uuid.UUID{opp.ID}, roc); ch == nil {
		t.Fatal("Lightbringer's Glimmer beside Wingmate Roc's count of attackers did not ask")
	}
}
