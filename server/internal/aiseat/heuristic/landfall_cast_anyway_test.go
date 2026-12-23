package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// landfall_cast_anyway_test.go is Config.LandfallPayoffCastAnyway
// (landfall_first.go's topCastOnOffer, #7379, judged36,
// judged-ee4b6db0-520-s0): Zimone, Mystery Unraveler at four with four
// lands out, and a three-drop and a two-drop that spend five with the
// land. The bot casts Zimone this turn either way, so it goes before the
// land and the land's landfall makes its manifest.
func TestLandfallPayoffTheTurnCastsAnywayGoesFirst(t *testing.T) {
	zimone := creature(cardID(22), 0, "Zimone", 3, 3)
	zimone.TypeLine, zimone.ManaCost = "Legendary Creature — Human Wizard", "{2}{R}{R}"
	zimone = withLandfallPayoff(zimone, protocol.LandfallPayoffView{Tokens: 1})
	rigging := spell(cardID(23), 0, "Plain Enchantment", "{2}{R}")
	rigging.TypeLine = "Enchantment"
	lab := spell(cardID(24), 0, "Plain Artifact", "{2}")
	lab.TypeLine = "Artifact"
	in := payoffBeforeLand(t, 4, zimone, rigging, lab)
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Cast Zimone" {
		t.Errorf("chose %q (%s); want Zimone before the land", got, d.Reason)
	}
	off := withConfig(func(c *heuristic.Config) { c.LandfallPayoffCastAnyway = false })
	if got := chose(t, in, decide(t, off, in)); got == "Cast Zimone" {
		t.Errorf("with the switch off Zimone still went first: the test does not pin the switch")
	}
}
