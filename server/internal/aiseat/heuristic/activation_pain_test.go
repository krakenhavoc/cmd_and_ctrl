package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// activation_pain_test.go pins Config.ActivationPainReadsStack
// (activation_pain.go, #9987's first remainder): look24's Aurelia window,
// with an activated ability on offer whose {B} only City of Brass makes.

const totemDraw = "Black Totem: {1}{B}: Draw a card"

// aureliaActivation is aureliaWindow with the bot's artifact whose
// "{1}{B}: Draw a card" is on offer.
func aureliaActivation(t *testing.T, life int, cityHurts bool) aiseat.Input {
	t.Helper()
	in := aureliaWindow(t, life, cityHurts)
	totem := creature(cardID(20), 0, "Black Totem", 0, 0)
	totem.TypeLine = "Artifact"
	totem.Power, totem.Toughness = 0, 0
	totem.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: totemDraw, ManaCost: "{1}{B}", Purpose: &protocol.PurposeView{Draws: 1}}}
	in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, totem)
	in.Moves = append(in.Moves, activateMove(t, 0, totem.InstanceID, totemDraw, &legal.MoveCost{Mana: "{1}{B}"}))
	return in
}

func noActivationPain(c *heuristic.Config) { c.ActivationPainReadsStack = false }

// At 4 life with 3 on the stack, City of Brass's 1 is the last life: the
// activation is refused, and it is not with the switch off.
func TestActivationPainUnderStackDamageIsRefused(t *testing.T) {
	in := aureliaActivation(t, 4, true)
	on, off := rankValue(t, heuristic.New(), in, totemDraw), rankValue(t, withConfig(noActivationPain), in, totemDraw)
	if on > -1000 {
		logRank(t, heuristic.New(), in)
		t.Errorf("the draw through City of Brass at 4 life with 3 on the stack is %.2f, want it refused", on)
	}
	if off <= on {
		t.Errorf("with ActivationPainReadsStack off the draw is %.2f, on %.2f; the test no longer shows the difference", off, on)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == totemDraw {
		t.Errorf("chose %q, the activation that pays the last life", got)
	}
}

// A painless City of Brass, or life to spare, keeps the activation's price.
func TestActivationPainWithLifeToSpareKeepsItsPrice(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   aiseat.Input
	}{
		{"painless City", aureliaActivation(t, 4, false)},
		{"at 12 life", aureliaActivation(t, 12, true)},
	} {
		on, off := rankValue(t, heuristic.New(), tc.in, totemDraw), rankValue(t, withConfig(noActivationPain), tc.in, totemDraw)
		if on != off {
			t.Errorf("%s: the draw at %.3f with the switch, %.3f without; want the same", tc.name, on, off)
		}
	}
}

func TestActivationPainSwitch(t *testing.T) {
	if !heuristic.DefaultConfig().ActivationPainReadsStack || heuristic.BaselineConfig().ActivationPainReadsStack {
		t.Error("want ActivationPainReadsStack on in DefaultConfig and off in BaselineConfig")
	}
}
