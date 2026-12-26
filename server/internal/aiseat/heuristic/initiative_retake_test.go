package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// initiative_retake_test.go pins Config.PriceInitiativeRetakes (#8338,
// initiative_retake.go): the holder taking the initiative again ventures
// into Undercity (CR 726.5), and that venture is priced.

func noInitiativeRetakes() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceInitiativeRetakes = false
	return heuristic.NewWithConfig(cfg)
}

// Holding the initiative, Explore the Underdark and Undermountain
// Adventurer are each worth one venture more than with the switch off: the
// marker enters Undercity's topmost room. Without the initiative the
// switch changes nothing, since the crown price is already the take.
func TestInitiativeRetakePricesTheVenture(t *testing.T) {
	for holder, want := range map[int]bool{0: true, -1: false, 2: false} {
		v, moves := underdarkWindow(t, holder)
		on, off := valueOf(t, heuristic.New(), v, 1, moves...), valueOf(t, noInitiativeRetakes(), v, 1, moves...)
		if want && on <= off {
			t.Errorf("holding the initiative: Explore the Underdark scored %.2f, %.2f off; want the venture on top", on, off)
		}
		if !want && on != off {
			t.Errorf("initiative at %d: Explore the Underdark scored %.2f, %.2f off; want the same", holder, on, off)
		}
		v, moves = adventurerWindow(t, holder)
		on, off = valueOf(t, heuristic.New(), v, 1, moves...), valueOf(t, noInitiativeRetakes(), v, 1, moves...)
		if want && on <= off {
			t.Errorf("holding the initiative: Undermountain Adventurer scored %.2f, %.2f off; want the venture on top", on, off)
		}
		if !want && on != off {
			t.Errorf("initiative at %d: Undermountain Adventurer scored %.2f, %.2f off; want the same", holder, on, off)
		}
	}
}

// In Undercity already, the retake advances the marker there: from the
// Forge (whose only arrow leads to the Trap and the Arena) it is worth the
// better of those rooms, more than entering at the Secret Entrance.
func TestInitiativeRetakeAdvancesInUndercity(t *testing.T) {
	v, moves := underdarkWindow(t, 0)
	enter := valueOf(t, heuristic.New(), v, 1, moves...) - valueOf(t, noInitiativeRetakes(), v, 1, moves...)
	for i := range v.Seats {
		if v.Seats[i].ID == seatID(0).String() {
			v.Seats[i].Dungeon = &protocol.DungeonView{Key: "undercity", Room: "forge", Rooms: []protocol.DungeonRoomView{
				{Key: "forge", LeadsTo: []string{"trap", "arena"}}, {Key: "trap"}, {Key: "arena"}}}
		}
	}
	advance := valueOf(t, heuristic.New(), v, 1, moves...) - valueOf(t, noInitiativeRetakes(), v, 1, moves...)
	if advance <= enter {
		t.Errorf("in Undercity's Forge the retake is worth %.2f, entering it %.2f; want more", advance, enter)
	}
}

func TestPriceInitiativeRetakesIsOffInBaselineConfig(t *testing.T) {
	if heuristic.BaselineConfig().PriceInitiativeRetakes || !heuristic.DefaultConfig().PriceInitiativeRetakes {
		t.Error("PriceInitiativeRetakes: want on in DefaultConfig and off in BaselineConfig")
	}
}
