package testsex

import (
	"errors"
	"sort"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #9885: a fetch land cracked while a trigger-order prompt is open.
//
// Triggered abilities are put on the stack before a player receives
// priority (CR 117.5, CR 603.3), and ordering them (CR 603.3b) is part
// of putting them there, so nobody may cast or activate a non-mana
// ability while the prompt is open. Before the fix the Delta's
// activation was accepted, went on the stack at once, and the two
// landfall triggers were then put ABOVE it: the fetch resolved last.

const tatyovaBenthicOracle9885 = "0715e860-3b3b-4331-9718-207973e94fee"

// setupDeltaUnderOrderPrompt9885 plays a Polluted Delta with Tatyova
// and Lotus Cobra out and returns the Delta's id and the open prompt.
func setupDeltaUnderOrderPrompt9885(t *testing.T) (*game.Game, uuid.UUID, *game.PendingChoice) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Tatyova, Benthic Druid", "Legendary Creature — Merfolk Druid", tatyovaBenthicOracle9885, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Lotus Cobra", "Creature — Snake", effectstest.B02LotusCobraOracle, false)
	delta := effectstest.B13PlayAs(t, g, 0, "Polluted Delta", "Land", effectstest.PollutedDeltaOracle)
	prompt := effectstest.PendingOfKind(g, game.PendingChoiceTriggerOrder)
	if prompt == nil {
		t.Fatalf("no trigger_order prompt after the land drop; pending triggers %d, choices %d", len(g.PendingTriggers), len(g.PendingChoices))
	}
	if len(g.PendingTriggers) == 0 {
		t.Fatalf("the prompt is open but no trigger is pending")
	}
	return g, delta, prompt
}

func TestFetchRefusedWhileTriggerOrderPromptOpen9885(t *testing.T) {
	g, delta, prompt := setupDeltaUnderOrderPrompt9885(t)
	me := g.Seats[0]
	life := me.Life

	err := g.ActivateCatalogAbility(me.ID, delta, 0, game.ActivateAbilityParams{})
	if !errors.Is(err, game.ErrChoicePending) {
		t.Fatalf("ActivateCatalogAbility under the order prompt = %v, want ErrChoicePending", err)
	}
	if _, onField := effectstest.BattlefieldCard(g, delta); !onField {
		t.Fatalf("the refused activation sacrificed the Delta")
	}
	if me.Life != life {
		t.Fatalf("the refused activation paid life: %d -> %d", life, me.Life)
	}
	if g.Stack.Size() != 0 {
		t.Fatalf("the refused activation put %d item(s) on the stack", g.Stack.Size())
	}

	// A cast is refused the same way (CR 117.5: nobody has priority).
	bolt := effectstest.B13HandCard(me, "Opt", "Instant", "")
	if err := g.CastSpell(me.ID, bolt, game.CastSpellParams{}); !errors.Is(err, game.ErrChoicePending) {
		t.Fatalf("CastSpell under the order prompt = %v, want ErrChoicePending", err)
	}

	// Answer the prompt in the order offered; the fetch is then legal,
	// goes on the stack above both landfall triggers and resolves first.
	if err := g.ResolveTriggerOrder(prompt.ID, prompt.Chooser, prompt.TriggerOrderIDs); err != nil {
		t.Fatalf("ResolveTriggerOrder: %v", err)
	}
	if err := g.ActivateCatalogAbility(me.ID, delta, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("ActivateCatalogAbility after the order is answered: %v", err)
	}
	items := make([]*game.StackItem, 0, len(g.StackMeta))
	for _, it := range g.StackMeta {
		if it != nil {
			items = append(items, it)
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Seq < items[j].Seq })
	if len(items) != 3 {
		t.Fatalf("stack has %d item(s), want 3 (two landfall triggers and the fetch)", len(items))
	}
	if top := items[2]; top.SourceCardID != delta || top.Kind != game.StackItemActivated {
		t.Fatalf("top of stack = %q from %s, want the Delta's search", top.Label, top.SourceCardID)
	}
	for _, it := range items[:2] {
		if it.Kind != game.StackItemTriggered {
			t.Fatalf("under the fetch: %q, want the two landfall triggers", it.Label)
		}
	}
}

// A mana ability stays available under the prompt: it uses no stack
// and needs no priority (CR 605.3a), and the gate is about the stack.
func TestManaAbilityStillAllowedUnderTriggerOrderPrompt9885(t *testing.T) {
	g, _, _ := setupDeltaUnderOrderPrompt9885(t)
	me := g.Seats[0]
	forest := effectstest.PushCatalogPermanent(g, me.ID, "Forest", "Basic Land — Forest", "", false)
	if err := g.ActivateManaAbility(me.ID, forest, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("ActivateManaAbility under the order prompt: %v", err)
	}
}
