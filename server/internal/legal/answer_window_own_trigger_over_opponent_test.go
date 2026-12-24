package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_own_trigger_over_opponent_test.go — #7859 (the owner's
// decision of 2026-12-24). With the seat's own trigger on top of an
// opponent's item, smart auto-pass passes unless a move answers the
// trigger. What makes that safe is that the opponent's item always gives
// the seat another window: it can't resolve until every player has passed
// in succession with it on top (CR 117.4, 608.1). These tests play that
// out through the engine.

var rhysticStudyCard = game.Card{Name: "Rhystic Study", TypeLine: "Enchantment", ManaCost: "{2}{U}",
	OracleID: "53236dd7-845a-444c-96d5-f41ed7325d8f"}

func counterspellAndIslands(g *game.Game, p *game.Player) uuid.UUID {
	lands(g, p, "Island", "Island", 2)
	return handCard(p, game.Card{Name: "Counterspell", TypeLine: "Instant", ManaCost: "{U}{U}", OracleID: oracleCounterspell})
}

// castDivination has the active player cast Divination in its first main
// phase, so "whenever an opponent casts" triggers go on the stack.
func castDivination(t *testing.T, g *game.Game, by *game.Player) uuid.UUID {
	t.Helper()
	advanceTo(t, g, game.StepPrecombatMain)
	id := handCard(by, game.Card{Name: "Divination", TypeLine: "Sorcery", ManaCost: "{2}{U}"})
	if err := g.CastSpell(by.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast Divination: %v", err)
	}
	return id
}

// passUntilOnStack passes priority until n items are on the stack and
// `seat` holds priority, answering no prompt.
func passUntilOnStack(t *testing.T, g *game.Game, seat *game.Player, n int) {
	t.Helper()
	for range 12 {
		if len(g.StackMeta) == n && g.Turn.PriorityHolder == seat.Seat {
			return
		}
		if len(g.StackMeta) < n {
			t.Fatalf("the stack fell to %d items before %s had priority with %d", len(g.StackMeta), seat.Name, n)
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	t.Fatalf("%s never had priority with %d items on the stack", seat.Name, n)
}

// resolveRhystic passes the table round until the seat's Rhystic Study
// trigger resolves, declines both of its prompts, and passes on until the
// seat has priority again.
func resolveRhystic(t *testing.T, g *game.Game, caster, seat *game.Player) {
	t.Helper()
	for range 12 {
		if len(g.PendingChoices) > 0 {
			break
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	if len(g.PendingChoices) == 0 {
		t.Fatal("the Rhystic Study trigger never asked for {1}")
	}
	if err := g.ResolvePayUnless(g.PendingChoices[0].ID, caster.ID, false); err != nil {
		t.Fatalf("decline {1}: %v", err)
	}
	if len(g.PendingChoices) == 0 {
		t.Fatal("the unpaid trigger never offered its draw")
	}
	if err := g.ResolveConfirm(g.PendingChoices[0].ID, seat.ID, false); err != nil {
		t.Fatalf("decline the draw: %v", err)
	}
	passUntilOnStack(t, g, seat, 1)
}

func offersCounter(g *game.Game, seat *game.Player, cs, target uuid.UUID) bool {
	for _, m := range movesFrom(legal.EnumerateFor(g, seat.ID), cs, legal.KindCast) {
		if paramsName(m, target) {
			return true
		}
	}
	return false
}

// TestOwnTriggerOverAnOpponentsSpellGetsAnotherWindow: whoever has passed
// already, the seat has priority again with the opponent's spell on top
// before that spell resolves, and the counter it held is still offered.
func TestOwnTriggerOverAnOpponentsSpellGetsAnotherWindow(t *testing.T) {
	for offset := 1; offset < 4; offset++ {
		g := newTable(t)
		for _, p := range g.Seats {
			clearHand(p)
		}
		active := g.Seats[g.Turn.ActiveSeat]
		me := g.Seats[(g.Turn.ActiveSeat+offset)%4]
		cs := counterspellAndIslands(g, me)
		battlefieldCard(g, me, rhysticStudyCard)
		div := castDivination(t, g, active)
		passUntilOnStack(t, g, me, 2)
		if !offersCounter(g, me, cs, div) {
			t.Fatalf("seat +%d: no Counterspell at Divination under the seat's own trigger", offset)
		}
		resolveRhystic(t, g, active, me)
		if !offersCounter(g, me, cs, div) {
			t.Errorf("seat +%d: no Counterspell at Divination once the trigger resolved", offset)
		}
	}
}

// TestOwnTriggersStackOverAnOpponentsSpell: two Rhystic Studies are two
// triggers above the spell. The seat has priority with one left, then with
// the spell alone.
func TestOwnTriggersStackOverAnOpponentsSpell(t *testing.T) {
	g := newTable(t)
	for _, p := range g.Seats {
		clearHand(p)
	}
	active := g.Seats[g.Turn.ActiveSeat]
	me := g.Seats[(g.Turn.ActiveSeat+2)%4]
	cs := counterspellAndIslands(g, me)
	src := battlefieldCard(g, me, game.Card{Name: "Your Source", TypeLine: "Artifact"})
	div := castDivination(t, g, active)
	pushAbilityAW(g, me, src, game.StackItemTriggered, "your trigger", nil)
	pushAbilityAW(g, me, src, game.StackItemTriggered, "your trigger", nil)
	for left := 3; left > 0; left-- {
		passUntilOnStack(t, g, me, left)
		if !offersCounter(g, me, cs, div) {
			t.Errorf("no Counterspell at Divination with %d items on the stack", left)
		}
		if left > 1 {
			if err := g.PassPriority(); err != nil {
				t.Fatalf("PassPriority: %v", err)
			}
		}
	}
}
