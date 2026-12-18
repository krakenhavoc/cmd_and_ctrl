package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// one_shot_cast_test.go: #6666. Lotus Petal's cast was charged the card
// in hand, priced below a pass, and cast in 2 of 17 seat-games.

const castPetal = "Cast Lotus Petal"

// petalTable is seat 0 in its main phase with Lotus Petal in hand, as a
// hand card shows it: its sacrifice mana ability, and no other row.
func petalTable(t *testing.T) aiseat.Input {
	t.Helper()
	petal := protocol.CardView{InstanceID: cardID(1), Name: "Lotus Petal", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Artifact", ManaCost: "{0}", KnownByYou: true,
		ManaAbilities: []protocol.ManaAbilityView{{Index: 0, Ref: "mana:0", Label: "{T}, Sacrifice Lotus Petal: Add one mana of any color.", TapCost: true, SacrificeCost: true}}}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(petal)), newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4))},
		withBattlefield(forests(3, 10)...), withTurn(9, 0, "precombat_main"),
	)
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), castMove(t, 0, petal.InstanceID, castPetal))
}

func TestOneShotCastIsNotChargedItsCard(t *testing.T) {
	in := petalTable(t)
	off := heuristic.DefaultConfig()
	off.PriceOneShotCasts = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got == castPetal {
		t.Fatalf("with PriceOneShotCasts off the heuristic cast Lotus Petal: the test shows nothing")
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != castPetal {
		t.Errorf("a free Lotus Petal: the heuristic chose %q, want the cast", got)
	}
}
