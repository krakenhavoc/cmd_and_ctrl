package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_horizon_explorer_9896_test.go — #9896 (trig179):
// Horizon Explorer's "lands you control enter untapped" is a replacement,
// and the trigger-order check read it as a reactor for every batch that
// moves a card ("Horizon Explorer watches cards changing zones", three
// times in trig159's audit, none of them putting a land onto the
// battlefield). It applies only to a land entering (CR 614.1c), so it
// declares LandEntriesOnly, and a batch whose entries can't be lands
// reads past it.

// Demonic Covenant's Demon, mill and self-sacrifice beside Athreos: no land
// enters, so the Explorer can't apply.
func TestHorizonExplorerBesideABatchThatPutsNoLandOntoTheBattlefieldDoesNotAsk(t *testing.T) {
	why, g, me := tTrig156Covenant(t, "Horizon Explorer")
	if why != "" {
		t.Fatalf("asked for an order: %q", why)
	}
	grave := me.Graveyard.Size()
	effectstest.SettleWithoutPrompts(t, g)
	if got := me.Graveyard.Size(); got != grave+3 {
		t.Errorf("graveyard %d → %d, want the two milled lands and the Covenant", grave, got)
	}
	if got := effectstest.CountOnBattlefield(g, "Demon", me.ID); got != 1 {
		t.Errorf("%d Demons, want 1", got)
	}
}

// The control: Uro's pair puts a land from hand onto the battlefield, so
// the Explorer may apply and the batch still asks.
func TestHorizonExplorerBesideABatchThatPutsALandOntoTheBattlefieldStillAsks(t *testing.T) {
	tapland := []t8572Land{{"Tapped Grove", "Land"}}
	board := func(g *game.Game, me *game.Player) {
		effectstest.PushCatalogPermanent(g, me.ID, "Horizon Explorer", "Creature — Human Scout", effectstest.OracleByName("Horizon Explorer"), false)
	}
	if asked, _ := t8572Uro(t, game.TriggerOrderWhenItMatters, false, "Tapped Grove", tapland, nil, board); asked != 1 {
		t.Errorf("asked %d times, want 1", asked)
	}
}
