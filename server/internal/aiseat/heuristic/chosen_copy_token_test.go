package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// chosen_copy_token_test.go is #7621's Config.ChosenCopyIsNewToken
// (chosen_copy_token.go).

func oldChosenCopies() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.ChosenCopyIsNewToken = false
	return heuristic.NewWithConfig(c)
}

// chosenCopyInput asks seat 0, in its precombat main phase, which of a and b to
// copy, with own the other permanents on the battlefield.
func chosenCopyInput(t *testing.T, a, b protocol.CardView, own ...protocol.CardView) aiseat.Input {
	t.Helper()
	src := creature(cardID(1), 0, "Source", 1, 1)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2)},
		withBattlefield(append([]protocol.CardView{src, a, b}, own...)...),
		withTurn(5, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "copy", Kind: "own_permanents", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
			Source: src.InstanceID, Reason: "Source — choose one of those creatures to copy",
			Options: []protocol.CardView{a, b}, ChooseMin: 1, ChooseMax: 1,
		}))
	return input(0, v,
		choiceMove(t, 0, "copy", "copy "+a.Name, map[string]any{"card_ids": []string{a.InstanceID}}),
		choiceMove(t, 0, "copy", "copy "+b.Name, map[string]any{"card_ids": []string{b.InstanceID}}),
	)
}

// A copy of a legend the bot already controls goes to the graveyard, or the
// one it had does: the smaller creature is the better copy.
func TestChosenCopySeesTheLegendRule(t *testing.T) {
	legend := func(c *protocol.CardView) { c.TypeLine = "Legendary Creature — Giant" }
	theirs := creature(cardID(2), 1, "Big Legend", 6, 6, legend)
	small := creature(cardID(3), 2, "Small", 3, 3)
	mine := creature(cardID(4), 0, "Big Legend", 6, 6, legend)

	in := chosenCopyInput(t, theirs, small, mine)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "copy Small" {
		t.Errorf("with the legend already in play the bot chose %q, want the copy it keeps", got)
	}
	if got := chose(t, in, decide(t, oldChosenCopies(), in)); got != "copy Big Legend" {
		t.Errorf("with ChosenCopyIsNewToken off the bot chose %q; the test no longer shows the difference", got)
	}
	// The guard: without one of its own the legend is still the best copy.
	in = chosenCopyInput(t, theirs, small)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "copy Big Legend" {
		t.Errorf("with no such legend of its own the bot chose %q, want the biggest", got)
	}
}

// The original's summoning sickness, counters and Equipment are not the
// copy's; its own haste is.
func TestChosenCopyIsAsFreshAsAToken(t *testing.T) {
	hasty := creature(cardID(2), 1, "Hasty", 5, 5, func(c *protocol.CardView) {
		c.Abilities = []string{"haste"}
		c.SummoningSick = true
	})
	grown := creature(cardID(3), 2, "Grown", 6, 6, func(c *protocol.CardView) {
		c.Abilities = []string{"haste", "shroud"}
		c.Counters = map[string]int{"+1/+1": 1}
	})
	greaves := protocol.CardView{
		InstanceID: cardID(4), Name: "Greaves", TypeLine: "Artifact — Equipment", Controller: seatID(2).String(),
		Owner: seatID(2).String(), KnownByYou: true,
		AttachedTo:  &protocol.TargetRefView{Kind: "card", ID: grown.InstanceID},
		AbilityRows: []protocol.AbilityRowView{{Kind: "static", Label: "Attached creature has haste and shroud."}},
	}
	in := chosenCopyInput(t, grown, hasty, greaves)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "copy Hasty" {
		t.Errorf("the bot chose %q, want the 5/5 whose copy can attack", got)
	}
	if got := chose(t, in, decide(t, oldChosenCopies(), in)); got != "copy Grown" {
		t.Errorf("with ChosenCopyIsNewToken off the bot chose %q; the test no longer shows the difference", got)
	}
}
