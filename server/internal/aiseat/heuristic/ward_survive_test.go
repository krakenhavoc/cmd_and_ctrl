package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ward_survive_test.go — Config.WardPaysToSurvive (#7168).
//
// survive1's seed 153001, round 10: m3c-tricky-terrain (seat 0 here) on 9
// life, Valgavoth, Harrower of Souls (9/9, "Ward—Pay 2 life") and Pitiless
// Plunderer (1/4) attacking it. It cast Beast Within at Valgavoth, then
// let the ward counter it rather than pay 2 life below the floor, and took
// 10. Paying leaves 7 life and 1 damage to take.

type wardCase struct {
	life       int
	valgavoth  int // Valgavoth's power
	plunderer  int // the other attacker's power
	step       string
	myTurn     bool
	removal    bool // Beast Within declares `remove`
	attackMe   bool // Valgavoth attacks the bot, not another seat
	blockOther bool // the bot blocked the Plunderer
}

func wardSurviveInput(t *testing.T, tc wardCase) aiseat.Input {
	t.Helper()
	const choiceID = "choice-ward"
	target := 0
	if !tc.attackMe {
		target = 2
	}
	valg := creature(cardID(1), 1, "Valgavoth, Harrower of Souls", tc.valgavoth, 9, attacking(target),
		func(c *protocol.CardView) { c.Abilities = []string{"Flying", "Ward—Pay 2 life."} })
	plund := creature(cardID(2), 1, "Pitiless Plunderer", tc.plunderer, 4, attacking(0))
	bf := []protocol.CardView{valg, plund}
	if tc.blockOther {
		bf = append(bf, creature(cardID(3), 0, "Elephant", 3, 3, blocking(cardID(2))))
	}
	bw := spell(cardID(9), 0, "Beast Within", "{2}{G}")
	if tc.removal {
		a := []string{"remove"}
		bw.Purpose = &protocol.PurposeView{Answers: &a}
	}
	item := protocol.StackItemView{
		ID: "item-bw", Kind: "spell", Controller: seatID(0).String(),
		SourceCardID: bw.InstanceID, Targets: []protocol.TargetRefView{{Kind: "card", ID: valg.InstanceID}},
	}
	active := 1
	if tc.myTurn {
		active = 0
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(tc.life)), newSeat(1), newSeat(2)},
		withBattlefield(bf...), withStack(bw), withStackItems(item), withTurn(10, active, tc.step),
		withChoice(protocol.PendingChoiceView{
			ID:           choiceID,
			Kind:         "confirm",
			Chooser:      seatID(0).String(),
			Source:       valg.InstanceID,
			Reason:       "Ward — pay 2 life, or it is countered",
			AcceptLabel:  "Pay 2 life",
			DeclineLabel: "Let it be countered",
			LifeCost:     2,
		}))
	yes, no := true, false
	pay := choiceMove(t, 0, choiceID, "Pay 2 life", map[string]any{"apply": yes})
	pay.Cost = &legal.MoveCost{Life: 2}
	return input(0, v, pay, choiceMove(t, 0, choiceID, "Let it be countered", map[string]any{"apply": no}))
}

func TestWardPaysToSurvive(t *testing.T) {
	base := wardCase{life: 9, valgavoth: 9, plunderer: 1, step: "declare_attackers", removal: true, attackMe: true}
	// These are WardPaysToSurvive's own limits, so WardPaysForRemoval
	// (#7830), which pays a ward on any of the bot's removal for what the
	// removal is worth, is off: with it on, every case but the last life
	// pays (TestAWardOnItsOwnRemovalIsPaid).
	survive := heuristic.DefaultConfig()
	survive.WardPaysForRemoval = false
	for _, tc := range []struct {
		name string
		mod  func(*wardCase)
		want string
	}{
		{"153001: pays, lives on 7 taking 1", func(*wardCase) {}, "Pay 2 life"},
		{"after blockers too", func(c *wardCase) { c.step = "declare_blockers" }, "Pay 2 life"},
		{"a blocked attacker does not count", func(c *wardCase) { c.plunderer = 8; c.blockOther = true }, "Pay 2 life"},
		{"not lethal anyway: the floor stands", func(c *wardCase) { c.valgavoth = 5 }, "Let it be countered"},
		{"dead even after paying: the floor stands", func(c *wardCase) { c.plunderer = 7 }, "Let it be countered"},
		{"Valgavoth attacks another seat", func(c *wardCase) { c.attackMe = false; c.plunderer = 9 }, "Let it be countered"},
		{"the spell is not removal", func(c *wardCase) { c.removal = false }, "Let it be countered"},
		{"not in combat", func(c *wardCase) { c.step = "precombat_main" }, "Let it be countered"},
		{"the bot's own turn", func(c *wardCase) { c.myTurn = true }, "Let it be countered"},
	} {
		c := base
		tc.mod(&c)
		in := wardSurviveInput(t, c)
		if got := chose(t, in, decide(t, heuristic.NewWithConfig(survive), in)); got != tc.want {
			t.Errorf("%s: chose %q, want %q", tc.name, got, tc.want)
		}
	}
	// The switch off is the arena's `heuristic-wardfloor`: the floor
	// declines it, and the bot dies.
	cfg := survive
	cfg.WardPaysToSurvive = false
	in := wardSurviveInput(t, base)
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in)); got != "Let it be countered" {
		t.Errorf("switch off: chose %q, want the floor's decline", got)
	}
}
