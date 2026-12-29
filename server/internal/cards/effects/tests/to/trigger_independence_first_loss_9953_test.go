package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_first_loss_9953_test.go — #9953: Valgavoth,
// Harrower of Souls' first-loss row sees only the active player's loss,
// so a batch that drains several players doesn't ask when that row can't
// trigger: on its controller's own turn, or when the active player isn't
// among the losers.

// The data150 batch (seed 15010502, turn 5 upkeep): on my own turn two
// opponents draw, and each loses 1 to the Crawler and is dealt 1 by the
// Unraveler. Valgavoth can't trigger on my turn.
func TestValgavothOnItsControllersTurnBesideLossesToTwoOpponentsDoesNotAsk(t *testing.T) {
	g, me, opp, val := firstLossBoard(t)
	other := g.Seats[2]
	g.WithWriteLock(func() { g.Turn.ActiveSeat = 0 })
	life, otherLife, hand := opp.Life, other.Life, len(me.Hand.Cards)
	g.WithWriteLock(func() {
		_ = g.DrawNForEffect(opp.ID, 1)
		_ = g.DrawNForEffect(other.ID, 1)
	})
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if life-opp.Life != 2 || otherLife-other.Life != 2 {
		t.Errorf("the opponents lost %d and %d, want 2 each", life-opp.Life, otherLife-other.Life)
	}
	if got := effectstest.CounterCount(g, val, game.CounterPlusOne); got != 0 {
		t.Errorf("Valgavoth has %d counters, want 0 on its controller's turn", got)
	}
	if got := len(me.Hand.Cards) - hand; got != 0 {
		t.Errorf("I drew %d, want 0", got)
	}
}

// On an opponent's turn, the losses fall on two other opponents and not
// on the active one: Valgavoth can't trigger, so the batch doesn't ask.
func TestValgavothBesideLossesToTwoBystandersDoesNotAsk(t *testing.T) {
	g, _, _, val := firstLossBoard(t)
	a, b := g.Seats[2], g.Seats[3]
	g.WithWriteLock(func() {
		_ = g.DrawNForEffect(a.ID, 1)
		_ = g.DrawNForEffect(b.ID, 1)
	})
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if got := effectstest.CounterCount(g, val, game.CounterPlusOne); got != 0 {
		t.Errorf("Valgavoth has %d counters, want 0", got)
	}
}
