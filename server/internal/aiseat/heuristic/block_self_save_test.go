package heuristic_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_self_save_test.go pins Config.BlockSelfSaves (block_saves.go,
// #7477), cut down from the bot27 audit's window (seed 7550107, round
// 10, seat 3): Yahenni, Undying Partisan attacks with "Sacrifice another
// creature: Yahenni gains indestructible", and its controller has
// creatures to sacrifice.

func yahenni() protocol.CardView {
	survive := []string{"survive", "sac_outlet"}
	y := creature(cardID(900), 1, "Yahenni, Undying Partisan", 6, 6, keywords("haste"))
	y.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Ref: "own:0",
		Label:          "Sacrifice another creature: Yahenni gains indestructible until end of turn.",
		SacrificeLabel: "another creature",
		Purpose:        &protocol.PurposeView{Answers: &survive}}}
	return y
}

func yahenniBoard(blockers ...protocol.CardView) blockTable {
	return blockTable{
		life:      30,
		attackers: []protocol.CardView{yahenni()},
		blockers:  blockers,
		others: []protocol.CardView{
			asToken(creature(cardID(904), 1, "Vampire", 1, 1)),
			creature(cardID(906), 2, "Bear", 2, 2), creature(cardID(907), 3, "Bear", 2, 2),
		},
		opp: []seatOpt{withHandCount(2)},
	}
}

func onYahenni(got []string) int {
	n := 0
	for _, g := range got {
		if strings.HasPrefix(g, "Yahenni") {
			n++
		}
	}
	return n
}

// Two 3/4s kill a 6/6 together, and its 6 damage kills one of them.
// The kill is the attacking player's to refuse for a 1/1 token, so the
// pair is not worth a card; with the switch off it is the whole kill.
func TestNoGangBlockOnAnAttackerThatSavesItself(t *testing.T) {
	b := yahenniBoard(creature(cardID(1), 0, "Brightcap Badger", 3, 4), creature(cardID(2), 0, "Ironshell Beetle", 3, 4))
	if got := b.declareAll(t, nil); onYahenni(got) == 2 {
		t.Fatalf("declared %q; want no double block on Yahenni", got)
	}
	if off := b.declareAll(t, func(c *heuristic.Config) { c.BlockSelfSaves = false }); onYahenni(off) != 2 {
		t.Fatalf("switch off: declared %q; want the old double block on Yahenni", off)
	}
}

// With nothing to sacrifice the row cannot be paid, and the kill is the
// bot's again.
func TestGangBlockWhenTheSelfSaveHasNoFodder(t *testing.T) {
	b := yahenniBoard(creature(cardID(1), 0, "Brightcap Badger", 3, 4), creature(cardID(2), 0, "Ironshell Beetle", 3, 4))
	b.others = b.others[1:]
	if got := b.declareAll(t, nil); onYahenni(got) != 2 {
		t.Fatalf("declared %q; want the double block that kills Yahenni with no creature to sacrifice", got)
	}
}

// A save that costs mana is the trick risk's to price, not this cap.
func TestSelfSaveWithManaIsNotFree(t *testing.T) {
	b := yahenniBoard(creature(cardID(1), 0, "Brightcap Badger", 3, 4), creature(cardID(2), 0, "Ironshell Beetle", 3, 4))
	y := b.attackers[0]
	y.ActivatedAbilities = append([]protocol.ActivatedAbilityView{}, y.ActivatedAbilities...)
	y.ActivatedAbilities[0].ManaCost = "{B}"
	b.attackers[0] = y
	got := b.declareAll(t, nil)
	off := b.declareAll(t, func(c *heuristic.Config) { c.BlockSelfSaves = false })
	if fmt.Sprint(got) != fmt.Sprint(off) {
		t.Fatalf("a {B} save: declared %q with the switch, %q without; want the same", got, off)
	}
}
