package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_order_delayed_epoch_trig117_test.go — #9098: blitz's "sacrifice
// it at the beginning of the next end step" and dash's "return it to its
// owner's hand" carry the blitzed or dashed object's epoch in
// Params.Amount, so the footprint check (#8038) refused them and every
// end step with another trigger asked "can't yet compare". Dash's haste
// record, pinned to the creature for as long as it stays, was then read
// as a ripple.

const treetopAmbusherOracle = "72949d87-76cd-472c-86b3-2b7d5fce3159"

func blitzBear(t *testing.T, g *game.Game, me *game.Player) {
	t.Helper()
	bear := effectstest.PushCatalogPermanent(g, me.ID, "Bear", "Creature — Bear", "", false)
	g.WithWriteLock(func() { g.ApplyBlitzRidersForEffect(bear, me.ID, "Bear — Blitz, sacrifice it") })
}

func dashAmbusher(t *testing.T, g *game.Game) {
	t.Helper()
	effectstest.CastWithAltCost(t, g, "Treetop Ambusher", "Creature — Elf Berserker", treetopAmbusherOracle, "dash")
	effectstest.PassPriorityAroundTable(t, g)
}

// Beside God-Pharaoh's Statue's drain the dash return doesn't ask, and
// the Ambusher is back in hand.
func TestDashEndStepReturnBesideStatueDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "God-Pharaoh's Statue", "Legendary Artifact", godPharaohsStatueOracle, false)
	dashAmbusher(t, g)
	if n := len(effectstest.BattlefieldIDsNamed(g, "Treetop Ambusher")); n != 1 {
		t.Fatalf("%d Ambushers on the battlefield before the end step, want 1", n)
	}
	life := opp.Life
	effectstest.AdvanceTo(t, g, game.StepEnd)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if n := len(effectstest.BattlefieldIDsNamed(g, "Treetop Ambusher")); n != 0 {
		t.Errorf("%d Ambushers still on the battlefield", n)
	}
	inHand := false
	for _, c := range me.Hand.Cards {
		inHand = inHand || c.Name == "Treetop Ambusher"
	}
	if !inHand {
		t.Error("the Ambusher is not back in its owner's hand")
	}
	if opp.Life != life-1 {
		t.Errorf("opponent at %d, want %d", opp.Life, life-1)
	}
}

// The blitz sacrifice is now described, so beside the Statue it no longer
// asks "can't yet compare". It still asks, for the blitzed creature's own
// granted "when this creature dies, draw a card", which the sacrifice
// triggers partway through the batch (left for a later change).
func TestBlitzEndStepSacrificeIsDescribedButItsOwnDrawStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "God-Pharaoh's Statue", "Legendary Artifact", godPharaohsStatueOracle, false)
	blitzBear(t, g, me)
	effectstest.AdvanceTo(t, g, game.StepEnd)
	ch := effectstest.SettleUntilOrderPrompt(t, g)
	if ch == nil {
		t.Fatal("no prompt: the blitzed Bear's own dies trigger reacts to the sacrifice")
	}
	if want := "Bear watches permanents leaving the battlefield."; ch.TriggerOrderWhy != want {
		t.Errorf("why = %q, want %q", ch.TriggerOrderWhy, want)
	}
}

// What can show keeps the prompt: Zulaport Cutthroat sees the blitzed
// creature die, and Platoon Dispenser's "if you control two or more other
// creatures" counts the dashed one.
func TestBlitzAndDashEndStepStillAskWhereTheOrderShows(t *testing.T) {
	for _, c := range []struct {
		name  string
		setup func(g *game.Game, me *game.Player)
	}{
		{"Zulaport sees the blitzed Bear die", func(g *game.Game, me *game.Player) {
			effectstest.PushCatalogPermanent(g, me.ID, "Zulaport Cutthroat", "Creature — Human Rogue Ally", effectstest.ZulaportOracle, false)
			effectstest.PushCatalogPermanent(g, me.ID, "God-Pharaoh's Statue", "Legendary Artifact", godPharaohsStatueOracle, false)
			blitzBear(t, g, me)
		}},
		{"Platoon Dispenser counts the dashed Ambusher", func(g *game.Game, me *game.Player) {
			effectstest.PushCatalogPermanent(g, me.ID, "Platoon Dispenser", "Artifact Creature — Construct", platoonDispenserOracle, false)
			effectstest.PushCatalogPermanent(g, me.ID, "Bear", "Creature — Bear", "", false)
			dashAmbusher(t, g)
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			effectstest.AdvanceToMain(t, g)
			c.setup(g, me)
			effectstest.AdvanceTo(t, g, game.StepEnd)
			if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
				t.Error("no prompt, want one")
			} else {
				t.Logf("%q", ch.TriggerOrderWhy)
			}
		})
	}
}
