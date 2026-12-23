package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counted_pick_test.go is #3615 judged41: Carpet of Flowers' "X is the
// number of Islands target opponent controls" goes to the opponent with
// the Islands (judged-7ea0c192-313-s0, judged-a64e442d-685-s0).

func countPickFlat() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PickCountsTargetsPermanents = false
	return heuristic.NewWithConfig(cfg)
}

func carpetChoice() protocol.PendingChoiceView {
	return protocol.PendingChoiceView{ID: "c1", Kind: "pick_target", Source: cardID(2), Reason: "target opponent",
		SharedTargetKey: "2ffc6372-f63b-4f32-8dd0-2d7938aeb412|triggered|0|Carpet of Flowers — you may add X mana of any one color, where X is the number of Islands target opponent controls|step0",
		PickTarget:      &protocol.LegalTargetsView{}}
}

func shockIsland(id string, controller int) protocol.CardView {
	c := land(id, controller)
	c.Name, c.TypeLine = "Hallowed Fountain", "Land — Plains Island"
	return c
}

// judged-7ea0c192-313-s0: only heuristic3 holds an Island; the bot aimed
// Carpet at heuristic2, the seat with Sol Ring and a Raven.
func TestCarpetOfFlowersTargetsTheSeatWithIslands(t *testing.T) {
	carpet := protocol.CardView{InstanceID: cardID(2), Name: "Carpet of Flowers", Owner: seatID(0).String(), Controller: seatID(0).String(), TypeLine: "Enchantment", KnownByYou: true}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(carpet,
			creature(cardID(20), 2, "Raven of Fell Omens", 1, 2), creature(cardID(21), 2, "Ghalta", 12, 12),
			island(cardID(30), 3),
			creature(cardID(22), 3, "Kinnan, Bonder Prodigy", 2, 2)),
		withTurn(8, 0, "precombat_main"), withChoice(carpetChoice()))
	moves := playerPickMoves(t, 1, 2, 3)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 2 {
		t.Fatalf("picked %d (%s), want heuristic3, the seat with the Island", i, why)
	}
	if i, why := decideOn(t, countPickFlat(), v, moves...); i == 2 {
		t.Errorf("with the switch off picked %d (%s), want the threat pick it made before judged41", i, why)
	}
}

// judged-a64e442d-685-s0: a shockland is an Island too, and the seat
// with two beats the seat with one.
func TestCarpetOfFlowersCountsEveryIsland(t *testing.T) {
	carpet := protocol.CardView{InstanceID: cardID(2), Name: "Carpet of Flowers", Owner: seatID(0).String(), Controller: seatID(0).String(), TypeLine: "Enchantment", KnownByYou: true}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(carpet,
			island(cardID(30), 2),
			creature(cardID(21), 2, "Ghalta", 12, 12),
			island(cardID(31), 3),
			shockIsland(cardID(32), 3)),
		withTurn(4, 0, "precombat_main"), withChoice(carpetChoice()))
	moves := playerPickMoves(t, 1, 2, 3)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 2 {
		t.Fatalf("picked %d (%s), want heuristic3, the seat with two Islands", i, why)
	}
}
