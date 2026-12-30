package testsex

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// visionaryAugmenterOracle is Visionary Augmenter (fabricate 2).
const visionaryAugmenterOracle = "1782bfd7-7d8f-4ed2-9d45-ba9adb41e996"

// #10185: fabricate's confirm says what each answer makes (the +1/+1
// counters a yes puts on the source, the Servos a no creates), so a
// policy can keep the Servos for a pending payoff that eats them, and a
// restore keeps both.
func TestFabricatePromptDeclaresTheCountersAndTheServos(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.CastHoldCreature(t, g, "Visionary Augmenter", "Creature — Dwarf Artificer", visionaryAugmenterOracle, 2, 1)
	g = effectstest.RestoreRoundTrip(t, g, true)
	found := false
	for _, ch := range protocol.ViewOfGame(g).PendingChoices {
		if ch.Kind != string(game.PendingChoiceConfirm) || ch.Chooser != me.ID.String() {
			continue
		}
		found = true
		if ch.AcceptCounters != 2 || ch.DeclineTokens != 2 || ch.AcceptTaps != "" {
			t.Errorf("accept_counters %d, decline_tokens %d, accept_taps %q; want 2, 2 and none", ch.AcceptCounters, ch.DeclineTokens, ch.AcceptTaps)
		}
	}
	if !found {
		t.Fatal("no fabricate confirm is pending")
	}
}
