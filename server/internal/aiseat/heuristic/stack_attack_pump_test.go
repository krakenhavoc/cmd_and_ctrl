package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// stack_attack_pump_test.go is #8217's Config.ReadsStackAttackPumps: an
// opponent's attack-trigger team pump still on the stack is added to the
// attack read at the bot in the declare attackers step.

// colossusDeclared gives giftWindow's Salvation Colossus its declared
// attack trigger, the row the stack item there is labelled from.
func colossusDeclared(in aiseat.Input) {
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; c.Name == "Salvation Colossus" {
			c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Other creatures get +2/+2 and indestructible",
				Purpose: &protocol.PurposeView{Fires: "you_attack", TeamPump: &protocol.PumpView{Power: 2, Toughness: 2, Keywords: []string{"indestructible"}}, TeamPumpOthers: true}}}
		}
	}
}

func noStackPumps() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.ReadsStackAttackPumps = false
	return heuristic.NewWithConfig(c)
}

// At 26 with no doubler: the attackers as they stand show 9, under half,
// and the Gift goes to the Colossus. With the pump on the stack read they
// deal 4 + 9 = 13, half of 26, and the Gift waits with the fog in hand.
func TestAStackAttackPumpIsReadAgainstTheFog(t *testing.T) {
	in, _ := giftWindow(t, 26)
	colossusDeclared(in)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "Gift the Colossus" {
		logRank(t, heuristic.New(), in)
		t.Fatalf("at 26 against 13 with the pump: spent the fog's mana on the Colossus")
	}
	if got := chose(t, in, decide(t, noStackPumps(), in)); got != "Gift the Colossus" {
		t.Errorf("switch off chose %q; the test no longer shows the miss", got)
	}
}

// The done-when's seq 1903 window with both the Nemesis that chose the bot
// and the Colossus's pump: the attack reads (4 + 9) × 2 = 26, as the seed
// dealt. At 37, 18 (the Nemesis alone) is under half the bot's life and
// 26 is over it, so only the pump read keeps the fog.
func TestSeq1903ReadsTwentySix(t *testing.T) {
	in, _ := giftWindow(t, 37)
	colossusDeclared(in)
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; c.Name == "Sawhorn Nemesis" {
			c.Purpose = &protocol.PurposeView{DoublesDamageToChosen: true}
			c.ChosenPlayerID = seatID(0).String()
		}
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "Gift the Colossus" {
		logRank(t, heuristic.New(), in)
		t.Fatalf("at 37 against a doubled, pumped 26: spent the fog's mana on the Colossus")
	}
	if got := chose(t, in, decide(t, noStackPumps(), in)); got != "Gift the Colossus" {
		t.Errorf("switch off chose %q; 18 at 37 should not hold the fog", got)
	}
}

// Guards: the pump doesn't reach its own source (TeamPumpOthers), nor
// another player's attackers, and an opponent's other triggers add nothing.
func TestAStackAttackPumpReachesOnlyItsControllersOthers(t *testing.T) {
	in, _ := giftWindow(t, 26)
	colossusDeclared(in)
	// The stack item now belongs to another opponent: it pumps that
	// seat's creatures, not seat 1's attackers.
	in.View.StackItems[0].Controller = seatID(2).String()
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Gift the Colossus" {
		t.Errorf("another seat's pump read into seat 1's attack: chose %q", got)
	}
}
