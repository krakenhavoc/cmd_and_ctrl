package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_valakut_sweep_9881_test.go — #9881 (judged125's
// audit, 12500204 T10): Valakut Exploration's end-step sweep beside the
// monarch's draw asked "can't yet compare Valakut Exploration's trigger".
// Its Build froze the cards exiled with it on the item's Payload, which the
// check refused, and the sweep was a closure. It is now
// FootprintPayloadExiledToGraveyardDamageEachOpponent: those cards, read
// and moved from exile to my graveyard, then that many damage to each
// opponent. A draw from my library touches neither.

// t207ValakutTable is my Valakut Exploration having exiled one card (of
// typeLine) with my land drop, me the monarch, and the turn at my end step
// with both triggers waiting.
func t207ValakutTable(t *testing.T, typeLine string, konrad bool) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.SeedPermanentWithOracle(g, me.ID, "Valakut Exploration", "Enchantment", effectstest.OracleByName("Valakut Exploration"))
	if konrad {
		effectstest.PushCatalogPermanent(g, me.ID, "Syr Konrad, the Grim", "Legendary Creature — Human Knight", effectstest.OracleByName("Syr Konrad, the Grim"), false)
	}
	exiled := effectstest.StackLibrary(me, "Stashed Card", typeLine, "{R}")
	for i := 0; i < 5; i++ {
		// Under the stashed card, so the monarch's draw has a card.
		me.Library.PushBottom(game.Card{InstanceID: uuid.New(), Name: "Library Card", TypeLine: "Instant",
			Owner: me.ID, Controller: me.ID})
	}
	effectstest.PlayLandFromHand(t, g, "Forest", "")
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(exiled) {
		t.Fatal("the landfall didn't exile the top card")
	}
	g.WithWriteLock(func() {
		if err := g.SetMonarchForEffect(me.ID); err != nil {
			t.Fatalf("monarch: %v", err)
		}
	})
	effectstest.AdvanceTo(t, g, game.StepEnd)
	return g, me, exiled
}

// The audit's batch: no order prompt; the card goes to my graveyard, each
// opponent takes 1, and I draw.
func TestValakutSweepBesideTheMonarchsDrawDoesNotAsk9881(t *testing.T) {
	g, me, exiled := t207ValakutTable(t, "Instant", false)
	hand := me.Hand.Size()
	var before []int
	for _, p := range g.Seats[1:] {
		before = append(before, p.Life)
	}
	if ch := effectstest.TriggerOrderPrompt(g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if !me.Graveyard.Contains(exiled) {
		t.Error("the exiled card isn't in my graveyard")
	}
	if got := me.Hand.Size(); got != hand+1 {
		t.Errorf("hand %d → %d, want the monarch's draw", hand, got)
	}
	for i, p := range g.Seats[1:] {
		if p.Life != before[i]-1 {
			t.Errorf("%s at %d, want %d", p.Name, p.Life, before[i]-1)
		}
	}
}

// Syr Konrad sees a creature card put into a graveyard from anywhere but
// the battlefield, so his trigger lands between the two: still asks.
func TestValakutSweepOfACreatureBesideSyrKonradStillAsks9881(t *testing.T) {
	g, _, _ := t207ValakutTable(t, "Creature — Bear", true)
	ch := effectstest.TriggerOrderPrompt(g)
	if ch == nil {
		t.Fatal("the sweep of a creature card beside Syr Konrad didn't ask")
	}
	if strings.Contains(ch.TriggerOrderWhy, "can't yet compare") {
		t.Errorf("asked because the sweep is undescribed: %q", ch.TriggerOrderWhy)
	}
}
