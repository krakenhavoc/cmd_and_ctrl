package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// ancient_cellarspawn_order_9958_test.go — #9958: Ancient Cellarspawn's
// drain declares its step (#8064's TargetPlayerLosesItemAmount), so beside
// Mesa Enchantress's draw (data150, seed 15010600 round 7) the batch
// doesn't ask for an order, and the opponent still loses the shortfall.
func TestAncientCellarspawnBesideADrawDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.PushCatalogPermanent(g, me.ID, "Ancient Cellarspawn", "Enchantment Creature — Horror", ancientCellarspawnOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Mesa Enchantress", "Creature — Human Druid", effectstest.B07MesaEnchantressOracle, false)
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatForTest(g, me, "BB")
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Test Horror", TypeLine: "Enchantment Creature — Horror", ManaCost: "{2}{B}", Owner: me.ID, Controller: me.ID})
	})
	before, hand := opp.Life, len(me.Hand.Cards)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatal(err)
	}
	if pick := effectstest.LatestPickTarget(g, me.ID); pick != nil {
		if err := g.ResolvePickTarget(pick.ID, me.ID, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID}); err != nil {
			t.Fatalf("pick target: %v", err)
		}
	}
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	// Mesa Enchantress's "you may" asks as it resolves (CR 603.5).
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.SettleWithoutPrompts(t, g)
	if got := before - opp.Life; got != 1 {
		t.Errorf("the opponent lost %d, want 1 (mana value 3, 2 spent)", got)
	}
	// The Horror left the hand; Mesa Enchantress drew one.
	if got := len(me.Hand.Cards) - (hand - 1); got != 1 {
		t.Errorf("drew %d, want 1", got)
	}
}
