package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_state_watch_8153_test.go — #8153, ADR 0018's
// fifty-seventh amendment: a "when you control no <permanents>" state
// trigger declares what it reads (game.StateWatch), so the board check
// reads past it when no item of the batch could make its state true. An
// opponent's Covetous Dragon no longer makes a Thopter and a draw ask.

const covetousDragonOracle = "bf7710cb-70cb-42fb-b840-cc4f385daa7a"

func TestCovetousDragonDeclaresWhatItsStateReads(t *testing.T) {
	rows := game.CatalogTriggers(covetousDragonOracle)
	if len(rows) != 1 || rows[0].State == "" || rows[0].StateWatch == nil {
		t.Fatalf("Covetous Dragon: rows %+v, want one state trigger with a StateWatch", rows)
	}
	if q := rows[0].StateWatch.ControlsNo; len(q.Types) != 1 || q.Types[0] != "artifact" || rows[0].StateWatch.Other {
		t.Errorf("Covetous Dragon's watch: %+v, want no artifacts", rows[0].StateWatch)
	}
}

// saiAndArchmageCast casts an artifact with Sai, Master Thopterist and
// Vedalken Archmage on my side: a Thopter and a draw, mine.
func saiAndArchmageCast(t *testing.T, g *game.Game, me *game.Player) {
	t.Helper()
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Sai, Master Thopterist", "Legendary Creature — Human Artificer", effectstest.B07SaiMasterThopteristOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Vedalken Archmage", "Creature — Vedalken Wizard", effectstest.B29VedalkenArchmageOracle, false)
	effectstest.CastCatalogSpell(t, g, "Test Bauble", "Artifact", "", nil)
}

// The issue's 5151507 T9 board: an opponent's Covetous Dragon beside their
// artifact. A Thopter enters under me and I draw: nothing touches the
// opponent's permanents, so the Dragon can't trigger in any order.
func TestAnOpponentsCovetousDragonDoesNotMakeAThopterAndADrawAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := effectstest.OpponentOf(g)
	effectstest.PushCatalogPermanent(g, opp.ID, "Covetous Dragon", "Creature — Dragon", covetousDragonOracle, false)
	effectstest.PushPermanentForTest(g, opp.ID, "Opp's Bauble", "", "Artifact")
	saiAndArchmageCast(t, g, me)
	if ch := effectstest.TriggerOrderPromptFor(g, me.ID); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
}

// A Dragon whose state holds now has triggered (CR 603.8), and the batch
// is not read past it: it still asks.
func TestACovetousDragonWhoseStateHoldsStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := effectstest.OpponentOf(g)
	effectstest.PushCatalogPermanent(g, opp.ID, "Covetous Dragon", "Creature — Dragon", covetousDragonOracle, false)
	saiAndArchmageCast(t, g, me)
	ch := effectstest.TriggerOrderPromptFor(g, me.ID)
	if ch == nil {
		t.Fatal("no prompt, want one")
	}
	t.Logf("%q", ch.TriggerOrderWhy)
}
