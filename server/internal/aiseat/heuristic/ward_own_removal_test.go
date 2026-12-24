package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ward_own_removal_test.go is Config.WardPaysForRemoval (#7830, data68).
//
// Seed 680408, round 7: lcc-explorers-of-the-deep (seat 0 here) at `life`
// cast Commit at dsc-endless-punishment's Valgavoth, Harrower of Souls
// (9/9 flier, "Ward—Pay 2 life"), in seat 1's upkeep, and was asked to
// pay the ward.
func commitAtValgavoth(t *testing.T, life int, removal bool) aiseat.Input {
	t.Helper()
	const choiceID = "choice-ward"
	valg := creature(cardID(1), 1, "Valgavoth, Harrower of Souls", 9, 9, commander(),
		func(c *protocol.CardView) {
			c.ManaCost = "{4}{B}{R}"
			c.Abilities = []string{"flying", "ward"}
			c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Ward—Pay 2 life"}}
		})
	commit := spell(cardID(9), 0, "Commit // Memory", "{3}{U}")
	if removal {
		a := []string{"remove"}
		commit.Purpose = &protocol.PurposeView{Answers: &a}
	}
	item := protocol.StackItemView{
		ID: "item-commit", Kind: "spell", Controller: seatID(0).String(),
		SourceCardID: commit.InstanceID, Targets: []protocol.TargetRefView{{Kind: "card", ID: valg.InstanceID}},
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1, withLife(40)), newSeat(2, withLife(28))},
		withBattlefield(valg), withStack(commit), withStackItems(item), withTurn(7, 1, "upkeep"),
		withChoice(protocol.PendingChoiceView{
			ID: choiceID, Kind: "confirm", Chooser: seatID(0).String(), Source: valg.InstanceID,
			Reason: "Ward — pay 2 life, or it is countered", AcceptLabel: "Pay 2 life",
			DeclineLabel: "Let it be countered", LifeCost: 2,
		}))
	yes, no := true, false
	pay := choiceMove(t, 0, choiceID, "Pay 2 life", map[string]any{"apply": yes})
	pay.Cost = &legal.MoveCost{Life: 2}
	return input(0, v, pay, choiceMove(t, 0, choiceID, "Let it be countered", map[string]any{"apply": no}))
}

// At 6 life the 2 life buys Valgavoth's removal: the bot pays. With the
// switch off it lets Commit be countered, as in seed 680408.
func TestAWardOnItsOwnRemovalIsPaid(t *testing.T) {
	in := commitAtValgavoth(t, 6, true)
	d := decide(t, heuristic.New(), in)
	t.Logf("on: %v (%s)", rankAll(heuristic.DefaultConfig(), in), d.Reason)
	if got := in.Moves[d.Index].Label; got != "Pay 2 life" {
		t.Errorf("6 life: chose %q (%s), want to pay the ward", got, d.Reason)
	}
	off := heuristic.DefaultConfig()
	off.WardPaysForRemoval = false
	t.Logf("off: %v", rankAll(off, in))
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "Let it be countered" {
		t.Errorf("switch off: chose %q, want the decline from before #7830", got)
	}
}

// The rule is for removal only, and never pays the last life.
func TestAWardIsNotPaidForNonRemovalOrWithTheLastLife(t *testing.T) {
	in := commitAtValgavoth(t, 6, false)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Let it be countered" {
		t.Errorf("not removal: chose %q, want the decline", got)
	}
	in = commitAtValgavoth(t, 2, true)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Let it be countered" {
		t.Errorf("2 life: chose %q, want the decline: paying is its last life", got)
	}
}
