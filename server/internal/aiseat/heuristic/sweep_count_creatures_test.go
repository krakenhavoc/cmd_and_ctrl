package heuristic_test

import (
	"fmt"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sweep_count_creatures_test.go pins #9934's Config.SweepCountsCreatures:
// Chain Reaction's damage is the number of creatures on the battlefield.

func noCreatureCount() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.SweepCountsCreatures = false
	return heuristic.NewWithConfig(c)
}

// chainReactionUnder is seed 14910101 round 7 in small: the bot (seat 0)
// has its own Chain Reaction on the stack and holds an artifact removal
// spell; seat 1 has a 7/7 artifact creature and Panharmonicon, and the
// table has `others` more creatures.
func chainReactionUnder(t *testing.T, others int) (aiseat.Input, string, string) {
	t.Helper()
	gonti := creature(cardID(1), 1, "Gonti, Canny Acquisitor", 7, 7)
	gonti.TypeLine = "Legendary Artifact Creature — Aetherborn Rogue"
	gonti.ManaCost = "{2}{U}{B}"
	gonti.IsToken = true
	panharmonicon := artifact(cardID(2), 1, "Panharmonicon")
	panharmonicon.ManaCost = "{2}"
	board := []protocol.CardView{gonti, panharmonicon}
	for i := range others {
		board = append(board, creature(cardID(30+i), 1+i%3, fmt.Sprintf("Bear %d", i), 2, 2))
	}
	chain := sorcery(cardID(9), 0, "Chain Reaction", "{2}{R}{R}",
		&protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "damage", AmountCounted: "creatures_on_battlefield"}})
	item := protocol.StackItemView{ID: "c", Kind: "spell", Controller: seatID(0).String(), SourceCardID: chain.InstanceID}
	// A sorcery, so hold_removal.go's instant hold stays out of it.
	v, mine := removalUnder(t, "Abrade", "Sorcery", chain, item, board...)
	atGonti := "Cast Abrade targeting Gonti, Canny Acquisitor"
	atPan := "Cast Abrade targeting Panharmonicon"
	in := input(0, v, passMove(0),
		castMove(t, 0, mine, atGonti, cardTarget(gonti.InstanceID)),
		castMove(t, 0, mine, atPan, cardTarget(panharmonicon.InstanceID)))
	return in, atGonti, atPan
}

// Thirteen creatures: Chain Reaction deals 13 to the 7/7, so the removal
// goes at the Panharmonicon it leaves.
func TestRemovalLeavesTheCreatureItsChainReactionKills(t *testing.T) {
	in, atGonti, atPan := chainReactionUnder(t, 12)
	if got := rankValue(t, heuristic.New(), in, atGonti); got >= 1 {
		t.Errorf("removal at a 7/7 under a 13-damage Chain Reaction priced %.3f, want under 1", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != atPan {
		t.Errorf("the heuristic chose %q, want %q", got, atPan)
	}
	if got := chose(t, in, decide(t, noCreatureCount(), in)); got != atGonti {
		t.Errorf("with SweepCountsCreatures off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// Two creatures: Chain Reaction deals 2, the 7/7 lives, and removal at
// it keeps its whole price.
func TestRemovalAtACreatureChainReactionLeaves(t *testing.T) {
	in, atGonti, _ := chainReactionUnder(t, 1)
	on := rankValue(t, heuristic.New(), in, atGonti)
	off := rankValue(t, noCreatureCount(), in, atGonti)
	if on <= off {
		t.Errorf("removal at a 7/7 a 2-damage Chain Reaction leaves priced %.3f, want above the half-price %.3f read with the switch off", on, off)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != atGonti {
		t.Errorf("the heuristic chose %q, want %q", got, atGonti)
	}
}
