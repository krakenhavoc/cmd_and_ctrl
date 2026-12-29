package teststo

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// trigger_order_star_suggest_9686_test.go — #9686: when a Star batch asks
// because its order picks the winner (trig127), the suggestion resolves
// first the hit whose departure completes its controller's own pair and
// last the one that completes another seat's. Seat a's Hellrider pings its
// last enemy a+3 and its ally a+1, both at 1 life, with enemy a+2 out:
// a+3 first wins seat a the game, a+1 first hands it to a+4 (enemies a+1
// and a+2). The room answers a "never" seat with the same suggestion
// (protocol.SuggestedTriggerOrder, #6721), so it wins too.

// starPingAt is the pending Hellrider trigger for an attacker at p: its
// attack event's defender.
func starPingAt(t *testing.T, g *game.Game, p uuid.UUID) uuid.UUID {
	t.Helper()
	for _, it := range g.PendingTriggers {
		if it != nil && it.Trigger != nil && it.Trigger.Event.Target == p {
			return it.ID
		}
	}
	t.Fatalf("no pending Hellrider trigger for an attacker at %s", p)
	return uuid.Nil
}

// resolveUntilOver passes priority until the stack is empty or the game
// has ended.
func resolveUntilOver(t *testing.T, g *game.Game) {
	t.Helper()
	for i := 0; i < 64 && g.Outcome == nil && !effectstest.StackFullyEmpty(g); i++ {
		if err := g.PassPriority(); err != nil {
			if g.Outcome != nil || errors.Is(err, game.ErrChoicePending) {
				continue
			}
			t.Fatalf("PassPriority: %v", err)
		}
	}
}

func TestStarSuggestionResolvesTheWinningPingFirst(t *testing.T) {
	reordered := 0
	for _, declaredEnemyFirst := range []bool{true, false} {
		g, me, enemy, ally, hellrider, bear := starHellriderTable(t, 1, 1, true)
		attacks := map[uuid.UUID]uuid.UUID{hellrider: enemy.ID, bear: ally.ID}
		if !declaredEnemyFirst {
			attacks = map[uuid.UUID]uuid.UUID{hellrider: ally.ID, bear: enemy.ID}
		}
		declareAt(t, g, attacks)
		c := effectstest.TriggerOrderPrompt(g)
		if c == nil {
			t.Fatal("no trigger-order prompt")
		}
		order := protocol.SuggestedTriggerOrder(g, c.ID)
		if len(order) != 2 {
			t.Fatalf("suggested %d items, want 2", len(order))
		}
		if want := starPingAt(t, g, enemy.ID); order[0] != want {
			t.Fatalf("declaredEnemyFirst=%v: the suggestion resolves the ally's ping first, which hands the game to seat a+4", declaredEnemyFirst)
		}
		view := protocol.ViewOfGame(g)
		for _, vc := range view.PendingChoices {
			if vc.ID == c.ID.String() && vc.TriggerOrderSuggestedWhy != "" {
				reordered++
				if !strings.Contains(vc.TriggerOrderSuggestedWhy, "Star game") {
					t.Errorf("the suggestion's reason is %q, want the Star rule", vc.TriggerOrderSuggestedWhy)
				}
			}
		}
		if err := g.ResolveTriggerOrder(c.ID, c.Chooser, order); err != nil {
			t.Fatal(err)
		}
		resolveUntilOver(t, g)
		if g.Outcome == nil || g.Outcome.Winner != me.ID {
			t.Fatalf("declaredEnemyFirst=%v: outcome %+v, want seat a (%s) to win", declaredEnemyFirst, g.Outcome, me.ID)
		}
	}
	// One of the two declarations had the ally's ping resolving first.
	if reordered != 1 {
		t.Errorf("the suggestion moved a trigger in %d of the 2 declarations, want 1", reordered)
	}
}

// Nobody out yet: no departure ends the game, so the batch doesn't ask
// and no option names whom it takes out (trig127's other case).
func TestStarTakesOutIsAbsentWhenNoPromptAsks(t *testing.T) {
	g, _, enemy, ally, hellrider, bear := starHellriderTable(t, 1, 1, false)
	declareAt(t, g, map[uuid.UUID]uuid.UUID{hellrider: enemy.ID, bear: ally.ID})
	if c := effectstest.TriggerOrderPrompt(g); c != nil {
		t.Fatalf("a trigger-order prompt opened: %q", c.TriggerOrderWhy)
	}
}
