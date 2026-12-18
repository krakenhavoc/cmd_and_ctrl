package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// marked_damage_test.go is #6771's Config.ReleaseMarkedKills.

func holdMarked() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.ReleaseMarkedKills = false
	return heuristic.NewWithConfig(c)
}

// boltWith is a Lightning Bolt that declares 3 damage at its pick.
func boltWith(id string) protocol.CardView {
	c := spell(id, 0, "Lightning Bolt", "{R}")
	c.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Damage: 3}}}
	return c
}

// markedTable: the bot's own main phase, Bolt and a two-drop in hand, an
// opposing 6/6 Sun Titan with `marked` damage on it.
func markedTable(t *testing.T, marked int) (in aiseat.Input, bolt string) {
	t.Helper()
	titan := creature(cardID(1), 1, "Sun Titan", 6, 6)
	titan.DamageMarked = marked
	witness := creature(cardID(21), 0, "Evolution Witness", 2, 2)
	witness.ManaCost = "{1}{G}"
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(boltWith(cardID(20)), witness)), newSeat(1, withHandCount(3)), newSeat(2, withHandCount(3))},
		withBattlefield(append([]protocol.CardView{titan}, manaLands(2, 0, 100)...)...),
		withTurn(9, 0, "postcombat_main"),
	)
	const label = "Bolt the Titan"
	return input(0, v, passMove(0),
		castMove(t, 0, cardID(20), label, cardTarget(titan.InstanceID)),
		castMove(t, 0, cardID(21), "Cast Evolution Witness")), label
}

// C 11031 sw, R6: Bite Down put 3 on Sun Titan. Bolt kills it now, and
// cleanup removes the damage (CR 514.2), so the Bolt is cast now.
func TestBoltFinishesADamagedCreatureNow(t *testing.T) {
	in, label := markedTable(t, 3)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != label {
		t.Errorf("chose %q with 3 damage on the Titan, want %q", got, label)
	}
	if got := chose(t, in, decide(t, holdMarked(), in)); got == label {
		t.Errorf("with ReleaseMarkedKills off the Bolt was cast too; the test no longer shows the difference")
	}
	// Undamaged, the Bolt does not kill the Titan: nothing changes.
	in, label = markedTable(t, 0)
	on, off := chose(t, in, decide(t, heuristic.New(), in)), chose(t, in, decide(t, holdMarked(), in))
	if on != off || on == label {
		t.Errorf("an undamaged Titan: chose %q with the release, %q without; want the same, not the Bolt", on, off)
	}
}
