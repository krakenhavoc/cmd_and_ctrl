package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// beneficial_pick_test.go is #6572's Config.PriceBeneficialPicks: a
// trigger's pick that helps what it picks.

func noBeneficialPicks() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceBeneficialPicks = false
	return heuristic.NewWithConfig(c)
}

// benefitView is a pick_target from source (the bot's Denizen) that the
// wire declares beneficial, over the given creatures.
func benefitView(source string, bf ...protocol.CardView) protocol.GameView {
	return newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(bf...),
		withTurn(6, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "benefit", Kind: "pick_target", Chooser: seatID(0).String(), Reason: "target creature",
			Source: source, PickTarget: &protocol.LegalTargetsView{Min: 1, Max: 1, Beneficial: true},
		}))
}

// The strength suite's case: a +1/+1 counter goes on the bot's own
// creature, not an opponent's Reveillark. Off, it goes on the Reveillark.
func TestABeneficialPickGoesToItsOwnCreature(t *testing.T) {
	denizen := creature(cardID(1), 0, "Ivy Lane Denizen", 2, 3)
	lark := creature(cardID(2), 1, "Reveillark", 4, 3)
	in := input(0, benefitView(denizen.InstanceID, denizen, lark),
		choiceMove(t, 0, "benefit", "counter on the Denizen", map[string]any{"target": cardTarget(denizen.InstanceID)}),
		choiceMove(t, 0, "benefit", "counter on the Reveillark", map[string]any{"target": cardTarget(lark.InstanceID)}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "counter on the Denizen" {
		t.Errorf("the heuristic chose %q, want its own Denizen", got)
	}
	if got := chose(t, in, decide(t, noBeneficialPicks(), in)); got != "counter on the Reveillark" {
		t.Errorf("with PriceBeneficialPicks off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// Ivy Lane Denizen and Scurry Oak: each counter on the Oak makes a
// Squirrel that triggers the Denizen again. After two counters on the
// Oak in a turn, the pick moves to the Squirrel and the loop ends.
func TestABeneficialTriggerStopsFeedingOneCreature(t *testing.T) {
	denizen := creature(cardID(1), 0, "Ivy Lane Denizen", 2, 3)
	oak := creature(cardID(2), 0, "Scurry Oak", 4, 4)
	squirrel := creature(cardID(3), 0, "Squirrel", 1, 1, func(c *protocol.CardView) { c.IsToken = true })
	in := input(0, benefitView(denizen.InstanceID, denizen, oak, squirrel),
		choiceMove(t, 0, "benefit", "counter on the Oak", map[string]any{"target": cardTarget(oak.InstanceID)}),
		choiceMove(t, 0, "benefit", "counter on the Squirrel", map[string]any{"target": cardTarget(squirrel.InstanceID)}),
	)
	pol := heuristic.New()
	for i := 0; i < 2; i++ {
		if got := chose(t, in, decide(t, pol, in)); got != "counter on the Oak" {
			t.Fatalf("pick %d: the heuristic chose %q, want its best creature, the Oak", i+1, got)
		}
	}
	if got := chose(t, in, decide(t, pol, in)); got != "counter on the Squirrel" {
		t.Errorf("third pick: the heuristic chose %q, want the counter moved off the Oak", got)
	}
}
