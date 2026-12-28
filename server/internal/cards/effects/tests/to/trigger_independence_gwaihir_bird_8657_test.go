package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_gwaihir_bird_8657_test.go — #8657's Gwaihir row
// (trig94: 9400300 t14, 9400301 t5 beside Tenuous Truce's draws). Gwaihir,
// Greatest of the Eagles' end step declares its Bird, but the Bird's own
// "Whenever this creature attacks" made the token template read as
// rules-bearing, so every batch beside it asked. That row can only trigger
// as attackers are declared (CR 508.3a, 508.4), never while the batch
// resolves.

const (
	endStepDraw8657  = "test-8657-end-step-draw"
	endStepBirds8657 = "test-8657-end-step-bird-reader"
)

// t8657Gwaihir is Gwaihir after I gained 3 life this turn, beside one
// more permanent of mine, at my end step, settled to the first order
// prompt.
func t8657Gwaihir(t *testing.T, beside ...[3]string) (g *game.Game, me *game.Player, hand int, ch *game.PendingChoice) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me = g.Seats[g.Turn.ActiveSeat]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Gwaihir, Greatest of the Eagles", "Legendary Creature — Bird Noble",
		effectstest.OracleByName("Gwaihir, Greatest of the Eagles"), false)
	for _, c := range beside {
		effectstest.PushCatalogPermanent(g, me.ID, c[0], c[1], c[2], false)
	}
	for i := 0; i < 3; i++ {
		effectstest.B02TopOfLibrary(me, "Library Card", "Instant")
	}
	effectstest.GainLifeNow(t, g, uuid.New(), me, 3)
	hand = me.Hand.Size()
	effectstest.AdvanceTo(t, g, game.StepEnd)
	return g, me, hand, effectstest.SettleUntilOrderPrompt(t, g)
}

func drawProbe8657(t *testing.T) [3]string {
	effectstest.RegisterForTest(t, effects.Spec{OracleID: endStepDraw8657, Name: "End Step Draw Probe", Triggered: []game.TriggeredAbility{
		effects.AtYourEndStep("End Step Draw Probe — draw a card", effects.Do(effects.DrawCards{N: 1})),
	}})
	return [3]string{"End Step Draw Probe", "Enchantment", endStepDraw8657}
}

// The 9400301 t5 shape: the Bird beside a draw. Failed on develop.
func TestGwaihirsBirdBesideADrawDoesNotAsk(t *testing.T) {
	g, me, hand, ch := t8657Gwaihir(t, drawProbe8657(t))
	if ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if got := effectstest.CountOnBattlefield(g, "Bird", me.ID); got != 1 {
		t.Errorf("%d Birds, want 1", got)
	}
	if got := me.Hand.Size(); got != hand+1 {
		t.Errorf("hand %d → %d, want one card drawn", hand, got)
	}
}

// Soul's Attendant sees the Bird enter, and its "you may" keeps the prompt.
// (Soul Warden's fixed gain for the Bird commutes with the batch, #9791.)
func TestGwaihirsBirdBesideAnEntryWatcherStillAsks(t *testing.T) {
	_, _, _, ch := t8657Gwaihir(t, drawProbe8657(t),
		[3]string{"Soul's Attendant", "Creature — Human Cleric", effectstest.OracleByName("Soul's Attendant")})
	if ch == nil {
		t.Fatal("the Bird beside Soul's Attendant did not ask")
	}
}

// An item that counts the Birds I control still asks: the order decides
// whether the new Bird is there when it resolves.
func TestGwaihirsBirdBesideABirdCounterStillAsks(t *testing.T) {
	effectstest.RegisterForTest(t, effects.Spec{OracleID: endStepBirds8657, Name: "Bird Reader Probe", Triggered: []game.TriggeredAbility{
		effects.AtYourEndStep("Bird Reader Probe — gain 1 life if you control a Bird", effects.Do(
			effects.If{Cond: effects.CondBoard{Name: "a Bird you control", Test: func(ctx *effects.Context) bool {
				return effectstest.CountOnBattlefield(ctx.Game, "Bird", ctx.Controller()) >= 1
			}}, Then: []effects.Applier{effects.GainLife{Amount: 1}}})),
	}})
	if _, _, _, ch := t8657Gwaihir(t, [3]string{"Bird Reader Probe", "Enchantment", endStepBirds8657}); ch == nil {
		t.Fatal("the Bird beside a reader of the Birds did not ask")
	}
}
