package heuristic_test

import (
	"fmt"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// stack_pain_test.go pins #9987: look24's seed 2424100, turn 27, the bot
// on 4 life in heuristic1's declare attackers step, seven creatures
// attacking it and Aurelia's "3 damage to each opponent" on the stack.

// aureliaWindow is the window in small. City of Brass is the bot's only
// black source; Sacred Foundry, two Mountains and Llanowar Elves are the
// rest.
func aureliaWindow(t *testing.T, life int, cityHurts bool) aiseat.Input {
	t.Helper()
	utter := spell(cardID(1), 0, "Utter End", "{2}{W}{B}")
	utter.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	tp := spell(cardID(2), 0, "Teferi's Protection", "{2}{W}")
	tp.Purpose = &protocol.PurposeView{Answers: &[]string{"survive", "protect", "prevent"}, SurvivePhasesOut: true}
	city := namedLand(cardID(10), "City of Brass", "Land", tapsFor("{W|U|B|R|G}"))
	if cityHurts {
		city.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "1 damage to you"}}
	}
	bf := []protocol.CardView{
		city,
		namedLand(cardID(11), "Sacred Foundry", "Land — Mountain Plains", tapsFor("{R|W}")),
		namedLand(cardID(12), "Mountain", "Basic Land — Mountain", tapsFor("{R}")),
		namedLand(cardID(13), "Mountain", "Basic Land — Mountain", tapsFor("{R}")),
	}
	aurelia := aureliaLawAbove(cardID(30))
	aurelia.AttackingTarget, aurelia.Tapped = seatID(0).String(), true
	adeline := creature(cardID(31), 1, "Adeline, Resplendent Cathar", 4, 4, attacking(0), tapped())
	bf = append(bf, aurelia, adeline)
	for i := range 5 {
		bf = append(bf, creature(cardID(40+i), 1, fmt.Sprintf("Human %d", i), 1, 1, attacking(0), tapped()))
	}
	v := newView([]protocol.PlayerView{
		newSeat(0, withLife(life), withHand(utter, tp)),
		newSeat(1, withLife(30)), newSeat(2, withLife(30)), newSeat(3, withLife(30)),
	}, withBattlefield(bf...), withTurn(27, 1, "declare_attackers"),
		withStackItems(protocol.StackItemView{ID: cardID(90), Kind: "triggered", Controller: seatID(1).String(), SourceCardID: aurelia.InstanceID,
			Label: aureliaDamageLabel}))
	return input(0, v,
		passMove(0),
		castMove(t, 0, utter.InstanceID, "Utter End at Adeline", cardTarget(adeline.InstanceID)),
		castMove(t, 0, tp.InstanceID, "Teferi's Protection"),
	)
}

func noStackPain(c *heuristic.Config)   { c.CastPainReadsStack = false }
func noStackShield(c *heuristic.Config) { c.ShieldReadsStackDamage = false }

// The seed: Utter End through City of Brass at 4 life, with 3 coming, is
// refused, and Teferi's Protection is cast now.
func TestPainUnderStackDamageIsRefused(t *testing.T) {
	in := aureliaWindow(t, 4, true)
	if v := rankValue(t, heuristic.New(), in, "Utter End at Adeline"); v >= 0 {
		logRank(t, heuristic.New(), in)
		t.Errorf("Utter End through City of Brass at %.2f, want it refused", v)
	}
	if v := rankValue(t, withConfig(noStackPain), in, "Utter End at Adeline"); v <= 0 {
		t.Errorf("with CastPainReadsStack off Utter End at %.2f, want the old price above passing", v)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Teferi's Protection" {
		logRank(t, heuristic.New(), in)
		t.Errorf("chose %q, want Teferi's Protection", got)
	}
	if got := chose(t, in, decide(t, withConfig(noStackShield), in)); got == "Teferi's Protection" {
		t.Errorf("with ShieldReadsStackDamage off still chose the shield; the test no longer shows its price")
	}
}

// Guards: a City of Brass that doesn't hurt, or life to spare, keeps the
// removal's price.
func TestPainWithLifeToSpareKeepsItsPrice(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   aiseat.Input
	}{
		{"painless City", aureliaWindow(t, 4, false)},
		{"at 12 life", aureliaWindow(t, 12, true)},
	} {
		on, off := rankValue(t, heuristic.New(), tc.in, "Utter End at Adeline"), rankValue(t, withConfig(noStackPain), tc.in, "Utter End at Adeline")
		if on != off {
			t.Errorf("%s: Utter End at %.3f with the switch, %.3f without; want the same", tc.name, on, off)
		}
	}
}

func TestStackPainSwitches(t *testing.T) {
	d, b := heuristic.DefaultConfig(), heuristic.BaselineConfig()
	if !d.CastPainReadsStack || !d.ShieldReadsStackDamage || b.CastPainReadsStack || b.ShieldReadsStackDamage {
		t.Error("want CastPainReadsStack and ShieldReadsStackDamage on in DefaultConfig and off in BaselineConfig")
	}
}
