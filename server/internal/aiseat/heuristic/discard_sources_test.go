package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// discard_sources_test.go pins #3615's DiscardBySources: the strength
// suite's discard-dead positions, where the bot, tapped out at the end
// of its turn with 25 lands, discarded Swan Song to keep an Island.
func TestTheCleanupDiscardPitchesADeadLandNotASpell(t *testing.T) {
	island := manaLand(cardID(1), 0, "Island", "Basic Land — Island", "{U}")
	swan := spell(cardID(2), 0, "Swan Song", "{U}")
	var bf []protocol.CardView
	for i := 0; i < 10; i++ {
		bf = append(bf, manaLand(cardID(100+i), 0, "Island", "Basic Land — Island", "{U}"))
		bf[i].Tapped = true
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(island, swan)), newSeat(1)},
		withBattlefield(bf...), withTurn(12, 0, "cleanup"))
	in := input(0, v,
		discardMove(t, 0, "discard Swan Song", cardID(2)),
		discardMove(t, 0, "discard Island", cardID(1)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "discard Island" {
		t.Errorf("chose %q, want the dead land", got)
	}
	off := heuristic.DefaultConfig()
	off.DiscardBySources = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "discard Swan Song" {
		t.Errorf("DiscardBySources off chose %q, want the old answer", got)
	}
}
