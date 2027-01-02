package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_echoing_assault_10406_test.go — #10406 (trig208's
// replay of seed 204000, T14 and T15): Echoing Assault's attack trigger was
// a closure, so beside Combat Calligrapher's Inklings it asked "The game
// can't yet compare Echoing Assault's trigger". It is now a Do step that
// declares a 1/1 token copy of its target, tapped and attacking the player
// the attack is at (FootprintCreateTokenCopyOfTarget with
// TokenAttackingThatPlayer); the end-step sacrifice it schedules is a
// delayed trigger, ordered on its own when it triggers.

// t208AssaultAttack puts Echoing Assault (and, with calligrapher, Combat
// Calligrapher) under seat 0 and attacks seat 1 with a Grizzly Bears, then
// returns the prompt asked, if any.
func t208AssaultAttack(t *testing.T, calligrapher bool, extra func(g *game.Game, me *game.Player) []uuid.UUID) (*game.Game, *game.PendingChoice) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Echoing Assault", "Enchantment", effectstest.OracleByName("Echoing Assault"), 0, 0)
	if calligrapher {
		effectstest.B12Push(g, me.ID, "Combat Calligrapher", "Creature — Bird Cleric", t82CalligrapherOracle, 3, 3)
	}
	var attackAlso []uuid.UUID
	if extra != nil {
		attackAlso = extra(g, me)
	}
	bear := effectstest.B12Push(g, me.ID, "Grizzly Bears", "Creature — Bear", effectstest.OracleByName("Grizzly Bears"), 2, 2)
	me.TriggerOrder = game.TriggerOrderWhenItMatters
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(bear, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	for _, id := range attackAlso {
		if err := g.DeclareAttacker(id, opp.ID); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
	}
	effectstest.LockInAttacks(t, g)
	// Echoing Assault's target is chosen as it goes on the stack, before
	// the order.
	for i := 0; i < 4 && len(g.PendingChoices) > 0 && g.PendingChoices[0].Kind == game.PendingChoicePickTarget; i++ {
		ch := g.PendingChoices[0]
		if err := g.ResolvePickTarget(ch.ID, ch.Chooser, game.TargetRef{Kind: game.TargetCard, ID: bear}); err != nil {
			t.Fatal(err)
		}
	}
	if ch := effectstest.TriggerOrderPromptFor(g, me.ID); ch != nil {
		t.Logf("asked %q", ch.TriggerOrderWhy)
	}
	return g, effectstest.TriggerOrderPromptFor(g, me.ID)
}

// t208AssaultSettle answers the target prompts (the Bears) and passes until
// the stack is empty.
func t208AssaultSettle(t *testing.T, g *game.Game) {
	t.Helper()
	for i := 0; i < 64; i++ {
		if len(g.PendingChoices) > 0 {
			ch := g.PendingChoices[0]
			switch ch.Kind {
			case game.PendingChoicePickTarget:
				if err := g.ResolvePickTarget(ch.ID, ch.Chooser, game.TargetRef{Kind: game.TargetCard, ID: ch.PickTargetCards[0]}); err != nil {
					t.Fatal(err)
				}
			case game.PendingChoiceTriggerOrder:
				if err := g.ResolveTriggerOrder(ch.ID, ch.Chooser, ch.TriggerOrderIDs); err != nil {
					t.Fatal(err)
				}
			default:
				t.Fatalf("a %q prompt opened", ch.Kind)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			return
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
}

// The seed 204000 batch: Echoing Assault's copy of the Bears beside Combat
// Calligrapher's Inkling, both tapped and attacking the same player.
func TestEchoingAssaultBesideCombatCalligrapherDoesNotAsk10406(t *testing.T) {
	g, ch := t208AssaultAttack(t, true, nil)
	if ch != nil {
		t.Fatal("a trigger-order prompt opened")
	}
	t208AssaultSettle(t, g)
	opp := g.Seats[1]
	var copies, inklings int
	for _, c := range g.Battlefield.Cards {
		if !c.IsToken() || !c.Tapped || c.AttackingTarget != opp.ID {
			continue
		}
		switch {
		case c.Name == "Grizzly Bears":
			if ch := c.Effective(); ch.Power != 1 || ch.Toughness != 1 {
				t.Errorf("the copy is %d/%d, want 1/1", ch.Power, ch.Toughness)
			}
			copies++
		case c.HasSubtypeWord("Inkling"):
			inklings++
		}
	}
	if copies != 1 || inklings != 1 {
		t.Errorf("%d Bears copies and %d Inklings attacking the opponent, want one of each", copies, inklings)
	}
}

// Wingmate Roc counts the attacking creatures as it resolves, and the copy
// joins them: the batch still asks.
func TestEchoingAssaultBesideWingmateRocStillAsks10406(t *testing.T) {
	_, ch := t208AssaultAttack(t, false, func(g *game.Game, me *game.Player) []uuid.UUID {
		return []uuid.UUID{effectstest.B12Push(g, me.ID, "Wingmate Roc", "Creature — Bird", t82WingmateRocOracle, 3, 4)}
	})
	if ch == nil {
		t.Fatal("Echoing Assault's copy beside Wingmate Roc's count did not ask")
	}
	if strings.Contains(ch.TriggerOrderWhy, "can't yet compare") {
		t.Errorf("asked %q, want the count of attackers as the reason", ch.TriggerOrderWhy)
	}
}
