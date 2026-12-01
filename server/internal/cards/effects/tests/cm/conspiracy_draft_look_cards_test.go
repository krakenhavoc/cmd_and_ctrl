package testscm

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Conspiracy cards that look while drafting (#6102).

const cdSpirePhantasmOracle = "d5fc017a-7517-4737-ad5b-cc45f1e139ea"

func TestConspiracyDraftLookCardsAreFull(t *testing.T) {
	for oracle, name := range map[string]string{
		"adfd33cb-086c-48f4-b443-ba971ff43684": "Cogwork Spy",
		cdSpirePhantasmOracle:                  "Spire Phantasm",
		"5e8c6894-c9ad-4a50-af13-c2d95395c71e": "Illusionary Informant",
		"e40daee2-f9e6-489f-b3dd-274e5a6b8604": "Whispergear Sneak",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: %q %v", name, spec.Name, ok)
		}
	}
}

func phantasmDraws(t *testing.T, notes ...game.DraftNote) int {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	g.SetDraftRecordForTest(me.ID, &game.DraftRecord{Notes: notes})
	effectstest.AdvanceToMain(t, g)
	before := me.Hand.Size()
	effectstest.CastHoldCreature(t, g, "Spire Phantasm", "Creature — Gargoyle Illusion", cdSpirePhantasmOracle, 3, 2)
	effectstest.PassPriorityAroundTable(t, g)
	return me.Hand.Size() - before
}

// "When this creature enters, if you guessed correctly for a card named
// Spire Phantasm, draw a card."
func TestSpirePhantasmDrawsOnlyAfterARightGuess(t *testing.T) {
	if got := phantasmDraws(t, game.DraftNote{Card: "Spire Phantasm", Kind: game.DraftNoteGuess, Name: "X", Right: true}); got != 1 {
		t.Errorf("a right guess drew %d, want 1", got)
	}
	if got := phantasmDraws(t, game.DraftNote{Card: "Spire Phantasm", Kind: game.DraftNoteGuess, Name: "X"}); got != 0 {
		t.Errorf("a wrong guess drew %d, want 0", got)
	}
	if got := phantasmDraws(t); got != 0 {
		t.Errorf("no draft drew %d, want 0", got)
	}
}
