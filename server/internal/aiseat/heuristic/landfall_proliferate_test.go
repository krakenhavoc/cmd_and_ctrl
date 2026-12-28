package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// landfall_proliferate_test.go — #9587, Config.LandfallProliferate
// (landfall_proliferate.go): judged117's otc-desert-bloom seat played its
// land and then cast Evolution Sage (seed 11710205 round 9, seed 11710207
// round 5), so the land proliferated nothing.

var landfallProliferateOff = withConfig(func(c *heuristic.Config) { c.LandfallProliferate = false })

func evolutionSage() protocol.CardView {
	c := creature(cardID(22), 0, "Evolution Sage", 3, 2)
	c.TypeLine, c.ManaCost = "Creature — Elf Druid", "{2}{G}"
	return withLandfallPayoff(c, protocol.LandfallPayoffView{Proliferate: 1})
}

func TestEvolutionSageIsCastBeforeTheLand(t *testing.T) {
	in := payoffBeforeThisLand(t, 4, forest(cardID(30)), evolutionSage())
	wantLand(t, landfallProliferateOff, in, "the back-out reads no landfall row on the Sage")
	wantFirst(t, heuristic.New(), in, "Cast Evolution Sage")
}

func TestEvolutionSageWaitsWhenItCrowdsOutTheBiggerCast(t *testing.T) {
	// Three lands and the drop: the Sage first leaves one mana and the
	// land, short of the four-drop that the land first pays for.
	in := payoffBeforeThisLand(t, 3, forest(cardID(30)), evolutionSage())
	big := creature(cardID(23), 0, "Big Four", 4, 4)
	big.TypeLine, big.ManaCost = "Creature — Beast", "{3}{G}"
	in.View.Seats[0].Hand.Cards = append(in.View.Seats[0].Hand.Cards, big)
	in.View.Seats[0].Hand.Count++
	wantLand(t, heuristic.New(), in, "the Sage first crowds out the four-drop the land pays for")
}
