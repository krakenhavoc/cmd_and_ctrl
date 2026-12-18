package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_target_test.go is #6625's judged-199558c5-157-s2: a removal
// spell with no creature to target buys the land drop nothing.

func grasp(id string, targets ...string) protocol.CardView {
	c := spell(id, 0, "Infernal Grasp", "{1}{B}")
	c.TargetMode = "creature"
	c.LegalTargets = &protocol.LegalTargetsView{Min: 1, Max: 1, Cards: targets}
	return c
}

// Round 9's seed 12x (orzhov, turn 2): Plains in play, Bojuka Bog and a
// Swamp in hand, Infernal Grasp the only spell the Swamp makes payable,
// and no creature on the table. The Swamp went in for the Grasp, and
// the Bog cost turn 3's mana.
func TestLandForASpellWithNoTargetIsIdle(t *testing.T) {
	bog := namedLand(cardID(1), "Bojuka Bog", "Land", tapsFor("{B}"))
	bog.Purpose = &protocol.PurposeView{LandEntry: "tapped"}
	lands := []protocol.CardView{
		untappedLand(cardID(2), "Swamp", "Basic Land — Swamp", "{B}"),
		bog,
	}
	bf := []protocol.CardView{untappedLand(cardID(10), "Plains", "Basic Land — Plains", "{W}")}
	three := creature(cardID(4), 0, "Nadier's Nightblade", 1, 2, withCost("{2}{B}"))
	spells := []protocol.CardView{grasp(cardID(3)), three}
	if got := chooseLand(t, heuristic.New(), lands, spells, bf); got != "Bojuka Bog" {
		t.Fatalf("played %s for an Infernal Grasp with nothing to target", got)
	}
	cfg := heuristic.DefaultConfig()
	cfg.LandSpellNeedsTarget = false
	if got := chooseLand(t, heuristic.NewWithConfig(cfg), lands, spells, bf); got != "Swamp" {
		t.Fatalf("with LandSpellNeedsTarget off played %s; the test no longer shows the difference", got)
	}
	// With a creature to destroy the Swamp buys the Grasp.
	spells[0] = grasp(cardID(3), cardID(20))
	if got := chooseLand(t, heuristic.New(), lands, spells, bf); got != "Swamp" {
		t.Fatalf("played %s; the Swamp casts the Grasp at a creature", got)
	}
}
