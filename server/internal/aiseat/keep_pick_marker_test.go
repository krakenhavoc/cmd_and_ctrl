package aiseat_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// keep_pick_marker_test.go — #7401. Config.SacrificeKeepsEngines reads an
// own_permanents prompt whose question carries heuristic.KeepPickMarker
// as naming what is kept, because the heuristic cannot import game. This
// test resolves the real Promise of Loyalty and fails if that wording
// drifts.
func TestPromiseOfLoyaltyQuestionCarriesTheKeepMarker(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.TdCreature(g, me.ID, "Kept", 2, 2)
	effectstest.TdCreature(g, me.ID, "Lost", 1, 1)
	effectstest.TdCastFromHand(t, g, game.Card{Name: "Promise of Loyalty", TypeLine: "Sorcery",
		OracleID: "e1d294e8-67b1-4a4a-86b8-f98f28a327d9", ManaCost: "{4}{W}"}, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOwnPermanents, me.ID)
	if c == nil {
		t.Fatal("Promise of Loyalty asked nothing; the test no longer reaches the pick")
	}
	if !strings.Contains(c.Reason, heuristic.KeepPickMarker) {
		t.Fatalf("Promise of Loyalty asks %q, which no longer contains heuristic.KeepPickMarker %q: "+
			"Config.SacrificeKeepsEngines would price the keep as a give-up", c.Reason, heuristic.KeepPickMarker)
	}
}
