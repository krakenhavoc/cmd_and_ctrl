package aiseat_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// spared_pick_marker_test.go — #7485. Config.PriceSparedPicks reads an
// own_permanents prompt whose question ends in heuristic.SparedPickMarker
// as naming what a destruction spares, because the heuristic cannot
// import game. This test resolves the real Duneblast and fails if that
// wording drifts.
func TestDuneblastQuestionCarriesTheSparedMarker(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.TdCreature(g, me.ID, "Kept", 2, 2)
	effectstest.TdCreature(g, me.ID, "Lost", 1, 1)
	effectstest.TdCastFromHand(t, g, game.Card{Name: "Duneblast", TypeLine: "Sorcery",
		OracleID: "14104a52-c4e8-4755-8196-7fa5c5a35f36", ManaCost: "{4}{W}{B}{G}"}, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOwnPermanents, me.ID)
	if c == nil {
		t.Fatal("Duneblast asked nothing; the test no longer reaches the pick")
	}
	if !strings.HasSuffix(c.Reason, heuristic.SparedPickMarker) {
		t.Fatalf("Duneblast asks %q, which no longer ends in heuristic.SparedPickMarker %q: "+
			"Config.PriceSparedPicks would leave it unpriced and spare nothing", c.Reason, heuristic.SparedPickMarker)
	}
}
