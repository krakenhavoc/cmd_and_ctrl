package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// issue8965_test.go pins #8965: Veiled Ascension's upkeep cloak declares
// its face-down 2/2 (`fires: your_upkeep`, `face_down: 1`), and the row
// yields that body over the engine window (firing_face_down.go).

func TestIssue8965Switch(t *testing.T) {
	if !heuristic.DefaultConfig().PriceFiringFaceDownBodies {
		t.Error("want PriceFiringFaceDownBodies on in DefaultConfig")
	}
	if heuristic.BaselineConfig().PriceFiringFaceDownBodies {
		t.Error("want PriceFiringFaceDownBodies off in BaselineConfig")
	}
}

func veiledAscension(id, fires string) protocol.CardView {
	c := engineCard(id, "Veiled Ascension", "{3}{W}")
	c.AbilityRows = []protocol.AbilityRowView{firingRow(protocol.PurposeView{Fires: fires, FaceDown: 1})}
	return c
}

// judged72 (seed 7272203, heuristic0, round 4): Veiled Ascension was a
// flat +2.50 enchantment and lost every one of its 32 offers. With the
// switch it outprices a bare 4-mana enchantment by more than a card;
// with it off the declared card is priced exactly as the undeclared one
// was.
func TestVeiledAscensionCloakIsPricedOverTheWindow(t *testing.T) {
	flat := engineCard(cardID(2), "Bare Enchantment", "{3}{W}")
	on, off := heuristic.DefaultConfig(), heuristic.DefaultConfig()
	off.PriceFiringFaceDownBodies = false
	for _, fires := range []string{"your_upkeep", "your_end_step"} {
		hand := []protocol.CardView{veiledAscension(cardID(1), fires), flat}
		with, without := engineRank(t, on, hand), engineRank(t, off, hand)
		if with[0] <= with[1]+on.Weights.Hand {
			t.Errorf("%s, switch on: Veiled Ascension %.3f, bare enchantment %.3f: want more than a card above", fires, with[0], with[1])
		}
		undeclared := veiledAscension(cardID(1), fires)
		undeclared.AbilityRows[0].Purpose = nil
		before := engineRank(t, on, []protocol.CardView{undeclared, flat})
		if !nearly(without[0], before[0]) || !nearly(without[1], before[1]) {
			t.Errorf("%s, switch off: Veiled Ascension %.3f, undeclared %.3f: want the price it had before #8965", fires, without[0], before[0])
		}
	}
}
