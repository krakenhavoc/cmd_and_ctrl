package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// self_target_sacrifice_test.go pins Config.VoidSelfTargetSacrifice
// (#7182): Seal of Cleansing is not sacrificed at itself.

func sealOfCleansing(id string) protocol.CardView {
	c := enchantment(id, 0, "Seal of Cleansing", "{1}{W}")
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: "Sacrifice this enchantment: Destroy target artifact or enchantment.",
		SacrificeSelf: true,
	}}
	return c
}

// MKC 151002 B turn 2 cut down: the bot's second main phase with the
// Seal it cast this turn and nothing else to do. The row is offered at
// the Seal itself and at an opponent's Sol Ring.
func TestSealOfCleansingIsNotSacrificedAtItself(t *testing.T) {
	seal := sealOfCleansing(cardID(1))
	ring := artifact(cardID(900), 1, "Sol Ring")
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2)},
		withBattlefield(append([]protocol.CardView{seal, ring}, manaLands(2, 0, 100)...)...),
		withTurn(2, 0, "postcombat_main"))
	v.Turn.PriorityHolder = 0
	self := activate(t, 0, seal.InstanceID, "Sacrifice the Seal at the Seal",
		map[string]any{"targets": []map[string]string{cardTarget(seal.InstanceID)}})
	in := input(0, v, passMove(0), self)

	off := heuristic.DefaultConfig()
	off.VoidSelfTargetSacrifice = false
	// judged27's RemovalRowsHarmOwn prices the Seal's pick of itself as
	// the loss of an own permanent too, so it goes off with this one.
	off.RemovalRowsHarmOwn = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != self.Label {
		t.Fatalf("switch off: chose %q, want the old self-targeted sacrifice (the test shows nothing)", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Fatalf("chose %q; want a pass: the ability cannot resolve", got)
	}

	// At an opponent's Sol Ring the row is priced as before.
	other := activate(t, 0, seal.InstanceID, "Sacrifice the Seal at the Sol Ring",
		map[string]any{"targets": []map[string]string{cardTarget(ring.InstanceID)}})
	in = input(0, v, passMove(0), self, other)
	pol := heuristic.New()
	offPol := heuristic.NewWithConfig(off)
	if on, was := rankValue(t, pol, in, other.Label), rankValue(t, offPol, in, other.Label); on != was {
		t.Errorf("the Sol Ring pick is %.2f with the switch and %.2f without; want the same", on, was)
	}
}
