package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_lord_shrink_test.go pins Config.BlockLordShrink
// (block_lord_shrink.go, #8167) on a board cut down from bot109's seed
// 10900106, round 11: a 6/6 attacks the bot on 30, and its only free
// creatures are Master of the Pearl Trident (2/2, "Other Merfolk you
// control get +1/+1") and Svyelun of Sea and Sky, 4/5 with Master's
// bonus. Together they deal 6 and kill the attacker. Their toughness adds
// up to 7, so the double block read as losing one of them; but 2 on
// Master and 4 on Svyelun kill both, because Svyelun is 3/4 once Master
// is gone.
func lordPair(atkPower, atkTough int) blockTable {
	atk := creature(cardID(900), 1, "Rumbling Baloth", atkPower, atkTough)
	svyelun := creature(cardID(2), 0, "Svyelun of Sea and Sky", 4, 5)
	svyelun.TypeLine = "Legendary Creature — Merfolk God"
	master := creature(cardID(1), 0, "Master of the Pearl Trident", 2, 2)
	master.TypeLine = "Creature — Merfolk"
	master.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "Other Merfolk you control get +1/+1."}}
	master.Anthems = []protocol.AnthemView{{Power: 1, Toughness: 1, Creatures: []string{svyelun.InstanceID}}}
	return blockTable{
		life:      30,
		attackers: []protocol.CardView{atk},
		blockers:  []protocol.CardView{master, svyelun},
		opp:       []seatOpt{withHandCount(1)},
	}
}

func TestADoubleBlockWithALordCountsThePartnerItShrinks(t *testing.T) {
	b := lordPair(6, 6)
	off := b.decide(t, func(c *heuristic.Config) { c.BlockLordShrink = false })
	if !strings.HasPrefix(off, "Block Rumbling Baloth with") {
		t.Fatalf("switch off: chose %q; want the old double block, read as losing one of the two", off)
	}
	if got := b.decide(t, nil); got != "No blocks" {
		t.Fatalf("30 life, a 6/6 that kills both Master and the 4/5 it pumps: chose %q; want no block", got)
	}
}

// A 5/4 can't reach both even with the lord dead first: 2 to Master
// leaves 3, one short of the shrunk 3/4 Svyelun. The block is the same
// either way.
func TestADoubleBlockWithALordTheAttackerCannotKillBothIsKept(t *testing.T) {
	b := lordPair(5, 4)
	on := b.decide(t, nil)
	off := b.decide(t, func(c *heuristic.Config) { c.BlockLordShrink = false })
	if on != off {
		t.Fatalf("a 5/4 can't kill Master and the shrunk 3/4 Svyelun: chose %q, %q with the switch off; want the same block", on, off)
	}
}
