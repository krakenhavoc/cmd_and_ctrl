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
// one that card made. Seat 1 holds four more cards to cast, as izzet did
// in seed 11311002 (#10369: with none, nothing more fires).
func punisherFiring(doubledBy string) func(*protocol.GameView) {
	return func(v *protocol.GameView) {
		punisherHand(4)(v)
		c := spell(cardID(30), 1, "Faithless Looting", "{R}")
		withStack(c)(v)
		withStackItems(
			protocol.StackItemView{ID: "item-30", Kind: "spell", Controller: seatID(1).String(), SourceCardID: c.InstanceID},
			protocol.StackItemView{ID: "item-31", Kind: "triggered", Controller: seatID(1).String(), SourceCardID: cardID(1), DoubledBy: doubledBy},
		)(v)
	}
}

// punisherHand sets the cards in seat 1's hand.
func punisherHand(n int) func(*protocol.GameView) {
	return func(v *protocol.GameView) {
		v.Seats[1].Hand = protocol.ZoneView{Kind: "hand", Owner: v.Seats[1].ID, Count: n}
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
		// #10369 (Config.PunisherNeedsCasts): seed 484801204, round 8.
		{"its controller has nothing left to cast", 1, []func(*protocol.GameView){punisherRow(true), punisherFiring(""), punisherHand(0)}, true},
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

// #10369: the narrowing's switch, and the baseline's.
func TestAPunisherWithNothingLeftToCastLetsNoHoldGo(t *testing.T) {
	in, label := holdTable(t, 1, "precombat_main", punisherRow(true), punisherFiring(""), punisherHand(0))
	off := heuristic.DefaultConfig()
	off.PunisherNeedsCasts = false
	if d := decide(t, heuristic.NewWithConfig(off), in); chose(t, in, d) != label {
		t.Fatalf("with PunisherNeedsCasts off chose %q (%q), want %q: the test shows nothing", chose(t, in, d), d.Reason, label)
	}
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != "Pass priority" {
		t.Errorf("chose %q (%q), want the hold: seat 1 has no card to cast", chose(t, in, d), d.Reason)
	}
	// A commander in the command zone is a cast left.
	v := in.View
	v.Seats[1].Command = protocol.ZoneView{Kind: "command", Owner: v.Seats[1].ID, Count: 1}
	in2 := input(0, v, in.Moves...)
	if d := decide(t, heuristic.New(), in2); chose(t, in2, d) != label {
		t.Errorf("with a commander to cast chose %q (%q), want %q", chose(t, in2, d), d.Reason, label)
	}
	if heuristic.BaselineConfig().PunisherNeedsCasts || !heuristic.DefaultConfig().PunisherNeedsCasts {
		t.Error("PunisherNeedsCasts is a default-on switch the baseline leaves off")
	}
}
