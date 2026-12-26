package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cast_punisher_hold_test.go is Config.CastPunisherReleasesHold (#8506):
// held instant removal goes at an opposing cast payoff, or the permanent
// doubling it, while its trigger is on the stack in its controller's turn.
// Seed 11311002 turn 10: Guttersnipe doubled by Veyran pinged the bot from
// 17 to 1 while Putrefy at Veyran (+22.80) was held for the end step.

// punisherRow makes the Ogre (cardID(1), seat 1) a cast payoff: 2 damage
// to each opponent, or with damages false, a payoff that only pays its
// controller.
func punisherRow(damages bool) func(*protocol.GameView) {
	return func(v *protocol.GameView) {
		pay := &protocol.CastPayoffView{Spells: "instant_or_sorcery", DamageEachOpponent: 2}
		if !damages {
			pay = &protocol.CastPayoffView{Spells: "instant_or_sorcery", FreeCast: true}
		}
		for i := range v.Battlefield.Cards {
			if v.Battlefield.Cards[i].InstanceID == cardID(1) {
				v.Battlefield.Cards[i].AbilityRows = []protocol.AbilityRowView{{
					Kind: "triggered", Label: "2 damage to each opponent",
					Purpose: &protocol.PurposeView{CastPayoff: pay},
				}}
			}
		}
	}
}

// punisherFiring puts seat 1's sorcery on the stack with the Ogre's
// trigger above it; doubledBy, when set, marks the trigger as the extra
// one that card made.
func punisherFiring(doubledBy string) func(*protocol.GameView) {
	return func(v *protocol.GameView) {
		c := spell(cardID(30), 1, "Faithless Looting", "{R}")
		withStack(c)(v)
		withStackItems(
			protocol.StackItemView{ID: "item-30", Kind: "spell", Controller: seatID(1).String(), SourceCardID: c.InstanceID},
			protocol.StackItemView{ID: "item-31", Kind: "triggered", Controller: seatID(1).String(), SourceCardID: cardID(1), DoubledBy: doubledBy},
		)(v)
	}
}

// veyranDoubles adds seat 1's doubler and points the Mortify at it.
func veyranDoubles(v *protocol.GameView) {
	vey := creature(cardID(2), 1, "Veyran, Voice of Duality", 2, 4)
	v.Battlefield.Cards = append(v.Battlefield.Cards, vey)
}

func TestHeldRemovalGoesAtAFiringCastPunisher(t *testing.T) {
	for _, tc := range []struct {
		name   string
		active int
		opts   []func(*protocol.GameView)
		hold   bool
	}{
		{"its controller's turn, its trigger on the stack", 1, []func(*protocol.GameView){punisherRow(true), punisherFiring("")}, false},
		{"its controller's turn, nothing on the stack", 1, []func(*protocol.GameView){punisherRow(true)}, true},
		{"another opponent's turn", 2, []func(*protocol.GameView){punisherRow(true), punisherFiring("")}, true},
		{"a payoff that only pays its controller", 1, []func(*protocol.GameView){punisherRow(false), punisherFiring("")}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in, label := holdTable(t, tc.active, "precombat_main", tc.opts...)
			off := heuristic.DefaultConfig()
			off.CastPunisherReleasesHold = false
			if d := decide(t, heuristic.NewWithConfig(off), in); chose(t, in, d) != "Pass priority" {
				t.Fatalf("with the switch off the heuristic chose %q (%q), want the hold: the test shows nothing", chose(t, in, d), d.Reason)
			}
			d := decide(t, heuristic.New(), in)
			got := chose(t, in, d)
			if tc.hold {
				if got != "Pass priority" || !strings.HasPrefix(d.Reason, "hold for an opponent's turn") {
					t.Errorf("chose %q (%q), want a pass that holds the removal", got, d.Reason)
				}
				return
			}
			if got != label {
				t.Errorf("chose %q (%q), want %q", got, d.Reason, label)
			}
		})
	}
}

func TestHeldRemovalGoesAtTheDoublerOfAFiringPunisher(t *testing.T) {
	in, _ := holdTable(t, 1, "precombat_main", punisherRow(true), veyranDoubles)
	// Point the Mortify at Veyran instead of the Ogre.
	v := in.View
	punisherFiring(cardID(2))(&v)
	in = input(0, v, passMove(0), castMove(t, 0, cardID(20), "Mortify Veyran", cardTarget(cardID(2))))
	off := heuristic.DefaultConfig()
	off.CastPunisherReleasesHold = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "Pass priority" {
		t.Fatalf("with the switch off the heuristic chose %q, want the hold: the test shows nothing", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Mortify Veyran" {
		t.Errorf("chose %q (%q), want Mortify Veyran: its extra Guttersnipe trigger is on the stack", got, d.Reason)
	}
	// Its doubled trigger is what counts: an undoubled one leaves it held.
	v2 := in.View
	v2.StackItems[1].DoubledBy = ""
	in2 := input(0, v2, passMove(0), castMove(t, 0, cardID(20), "Mortify Veyran", cardTarget(cardID(2))))
	if got := chose(t, in2, decide(t, heuristic.New(), in2)); got != "Pass priority" {
		t.Errorf("chose %q with no trigger Veyran doubled, want the hold", got)
	}
}

func TestBaselineHoldsRemovalFromAFiringPunisher(t *testing.T) {
	if heuristic.BaselineConfig().CastPunisherReleasesHold {
		t.Error("BaselineConfig releases held removal at a firing cast punisher; it is the pre-S66 heuristic")
	}
	if !heuristic.DefaultConfig().CastPunisherReleasesHold {
		t.Error("DefaultConfig holds removal from a firing cast punisher")
	}
}
