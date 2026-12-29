package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// loot_declined_cast_test.go is #9994's Config.LootSkipsDeclinedCasts:
// judged129's seed 12910102, game 3, round 8 in small. A walker on 3
// loyalty whose +2 is "Discard a card, then draw a card", twelve lands,
// and Heroic Intervention alone in hand, its cast on offer and declined
// with nothing to save.

func walkerWithHeldShield(t *testing.T) aiseat.Input {
	t.Helper()
	hi := spell(cardID(40), 0, "Heroic Intervention", "{1}{G}")
	hi.Purpose = &protocol.PurposeView{Answers: &[]string{"protect"}}
	in := lootOrLand(t, 12, lootLabel, []protocol.CardView{hi}, nil)
	// The land drop is made: the Mountain and its move go.
	in.View.Seats[0].Hand.Cards = in.View.Seats[0].Hand.Cards[1:]
	in.View.Seats[0].Hand.Count = 1
	in.Moves = []legal.Move{in.Moves[0], in.Moves[2], castMove(t, 0, hi.InstanceID, "Cast Heroic Intervention")}
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; c.Name == "Looting Walker" {
			c.Counters["loyalty"] = 3
		}
	}
	return in
}

func lootSkips(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.LootSkipsDeclinedCasts = on
	return heuristic.NewWithConfig(c)
}

func TestAWalkersLootDoesNotWaitForADeclinedCast(t *testing.T) {
	in := walkerWithHeldShield(t)
	const plus = "+2: Discard a card, then draw a card."
	if cast := rankValue(t, heuristic.New(), in, "Cast Heroic Intervention"); cast > 0 {
		t.Fatalf("Heroic Intervention's cast priced %+.2f; the window no longer declines it", cast)
	}
	on, off := rankValue(t, lootSkips(true), in, plus), rankValue(t, lootSkips(false), in, plus)
	if on <= off {
		t.Errorf("the +2 priced %+.2f, want above the %+.2f it has with the switch off", on, off)
	}
	// Charged as a card with no cast: the same +2 with no cast on offer.
	in.Moves = in.Moves[:2]
	if bare := rankValue(t, lootSkips(true), in, plus); bare != on {
		t.Errorf("the +2 priced %+.2f beside the declined cast, want the %+.2f it has with no cast on offer", on, bare)
	}
	if heuristic.BaselineConfig().LootSkipsDeclinedCasts {
		t.Error("BaselineConfig must keep the charge")
	}
}
