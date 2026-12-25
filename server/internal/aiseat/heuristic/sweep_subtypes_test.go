package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// Swarmyard Massacre counts and spares any of four subtypes.
func TestASweepCountsAndSparesSeveralSubtypes(t *testing.T) {
	const kin = "Insect,Rat,Spider,Squirrel"
	massacre := func(count string) protocol.CardView {
		return sorcery(cardID(1), 0, "Swarmyard Massacre", "{3}{B}{B}", &protocol.PurposeView{Sweep: &protocol.SweepView{
			Matches: "creatures", How: "minus", Amount: 2, AmountCounted: "subtype_you_control", CountSubtype: count, SparesSubtype: count}})
	}
	kind := func(id, line string) protocol.CardView {
		c := creature(id, 0, line, 1, 1)
		c.TypeLine = "Creature — " + line
		return c
	}
	board := []protocol.CardView{
		kind(cardID(10), "Rat"), kind(cardID(11), "Squirrel Druid"), kind(cardID(12), "Spider"),
		creature(cardID(20), 1, "Ogre", 5, 5), creature(cardID(21), 2, "Ogre", 5, 5),
	}
	cfg := heuristic.DefaultConfig()
	all := sweepCastValue(t, cfg, massacre(kin), "", board...)
	one := sweepCastValue(t, cfg, massacre("Rat"), "", board...)
	if all <= one+1 {
		t.Errorf("counting all four %.2f, Rats alone %.2f: three of them kill both 5/5s and lose nothing", all, one)
	}
}
