package testsbr

import (
	"cmp"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// c17_curse_attacker_control_test.go — #7466. A Curse whose attack trigger pays
// the attacking player is still the Curse controller's ability (CR 603.3a),
// so it is put on the stack with that player's batch (CR 603.3b), after the
// active player's triggers. Only the Gold is the attacker's.

const (
	curseOfOpulenceOracle = "ba0d3df2-3acf-46d7-8d64-8d67d1579adc"
	accorderPaladinOracle = "6891c8b7-7112-40dc-8b94-b84ad1885e5e"
)

// settleTriggerOrder answers any trigger-order prompt with its offered
// order, without passing priority.
func settleTriggerOrder(t *testing.T, g *game.Game) {
	t.Helper()
	for i := 0; i < 8; i++ {
		var prompt *game.PendingChoice
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoiceTriggerOrder {
				prompt = c
				break
			}
		}
		if prompt == nil {
			return
		}
		order := append([]uuid.UUID(nil), prompt.TriggerOrderIDs...)
		if err := g.ResolveTriggerOrder(prompt.ID, prompt.Chooser, order); err != nil {
			t.Fatalf("ResolveTriggerOrder: %v", err)
		}
	}
}

func TestCurseOfOpulenceAttackersGoldIsPlacedWithTheCurseControllersBatch(t *testing.T) {
	tb := c17CurseSetup(t, "Curse of Opulence", curseOfOpulenceOracle)
	g := tb.g
	// Battle cry gives the active player a trigger in the same drain.
	tb.attackers = append(tb.attackers,
		effectstest.BlbB1Push(g, tb.active.ID, "Accorder Paladin", "Creature — Human Knight", accorderPaladinOracle, 3, 1))
	for g.Turn.Step != game.StepDeclareAttackers {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	for _, a := range tb.attackers {
		if err := g.DeclareAttacker(a, tb.victim.ID); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
	}
	effectstest.LockInAttacks(t, g)
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceTriggerOrder {
			// Gold for the controller and Gold for the attacker cannot
			// change each other: the batch keeps its footprints.
			t.Errorf("a trigger-order prompt for %v over %d items: the two Gold triggers should not ask", c.Chooser, len(c.TriggerOrderIDs))
		}
	}
	settleTriggerOrder(t, g)

	battleCry, curses := -1, 0
	g.WithWriteLock(func() {
		var items []*game.StackItem
		for _, it := range g.StackMeta {
			if it != nil {
				items = append(items, it)
			}
		}
		slices.SortFunc(items, func(a, b *game.StackItem) int { return cmp.Compare(a.Seq, b.Seq) }) // bottom first
		for i, it := range items {
			switch {
			case strings.HasPrefix(it.Label, "Curse of Opulence"):
				curses++
				if it.Controller != tb.curseCtl.ID {
					t.Errorf("%q is controlled by %v, want the Curse's controller %v (CR 603.3a)", it.Label, it.Controller, tb.curseCtl.ID)
				}
				if battleCry < 0 {
					t.Errorf("%q is placed below the active player's battle cry: it joined the attacker's batch (CR 603.3b)", it.Label)
				}
			case it.Controller == tb.active.ID:
				battleCry = i
			}
		}
	})
	if curses != 2 {
		t.Fatalf("%d Curse of Opulence items on the stack, want 2", curses)
	}
	if battleCry < 0 {
		t.Fatal("the active player's battle cry is not on the stack")
	}

	effectstest.PassPriorityAroundTable(t, g)
	if got := c17Count(g, tb.curseCtl.ID, c17Named("Gold")); got != 1 {
		t.Errorf("the Curse's controller has %d Gold, want 1", got)
	}
	if got := c17Count(g, tb.active.ID, c17Named("Gold")); got != 1 {
		t.Errorf("the attacking opponent has %d Gold, want 1 (three attackers, one declaration)", got)
	}
}

// An item a snapshot from before #7466 holds was built with the attacking
// player as its controller. It still gives that player the Gold.
func TestCurseOfOpulenceItemControlledByTheAttackerResolvesAsBefore(t *testing.T) {
	tb := c17CurseSetup(t, "Curse of Opulence", curseOfOpulenceOracle)
	g := tb.g
	for g.Turn.Step != game.StepDeclareAttackers {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	for _, a := range tb.attackers {
		if err := g.DeclareAttacker(a, tb.victim.ID); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
	}
	effectstest.LockInAttacks(t, g)
	settleTriggerOrder(t, g)
	moved := false
	g.WithWriteLock(func() {
		for _, it := range g.StackMeta {
			if it != nil && strings.Contains(it.Label, "the attacking opponent") {
				it.Controller, it.Owner = tb.active.ID, tb.active.ID
				moved = true
			}
		}
	})
	if !moved {
		t.Fatal("no attacking-opponent Curse item on the stack")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := c17Count(g, tb.active.ID, c17Named("Gold")); got != 1 {
		t.Errorf("the attacking opponent has %d Gold, want 1", got)
	}
	if got := c17Count(g, tb.curseCtl.ID, c17Named("Gold")); got != 1 {
		t.Errorf("the Curse's controller has %d Gold, want 1", got)
	}
}
