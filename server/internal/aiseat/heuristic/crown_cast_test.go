package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crown_cast_test.go pins Config.PriceCrownCasts (#8104, crown_cast.go):
// a permanent whose enters row makes the bot the monarch is priced with
// the crown, while the bot is not the monarch.

const castCourt = "Cast Court of Locthwain"

// courtWindow is a four-seat main phase with Court of Locthwain in hand
// and four lands; monarch is the seat holding the crown, or -1 for none.
func courtWindow(t *testing.T, monarch int) aiseat.Input {
	t.Helper()
	id := cardID(20)
	court := protocol.CardView{InstanceID: id, Name: "Court of Locthwain", TypeLine: "Enchantment", ManaCost: "{2}{B}{B}",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true,
		AbilityRows: []protocol.AbilityRowView{
			{Kind: "triggered", Label: "You become the monarch", Enters: true, Purpose: &protocol.PurposeView{BecomesMonarch: true}},
		}}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(court)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(manaLands(4, 0, 100)...),
		withTurn(5, 0, "precombat_main"),
	)
	if monarch >= 0 {
		v.Monarch = seatID(monarch).String()
	}
	return input(0, v, passMove(0), castMove(t, 0, id, castCourt))
}

func noCrownCasts() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceCrownCasts = false
	return heuristic.NewWithConfig(cfg)
}

// With no monarch, or an opponent holding the crown, the cast takes it:
// CrownCards cards are added.
func TestCrownCastPricesTheCrown(t *testing.T) {
	for _, monarch := range []int{-1, 2} {
		in := courtWindow(t, monarch)
		on, off := rankValue(t, heuristic.New(), in, castCourt), rankValue(t, noCrownCasts(), in, castCourt)
		if on <= off+1 {
			t.Errorf("monarch %d: Court of Locthwain is %.2f, %.2f with the switch off: want the crown added", monarch, on, off)
		}
	}
}

// A bot that already wears the crown gains nothing from becoming it again.
func TestCrownCastIsNothingToTheMonarch(t *testing.T) {
	in := courtWindow(t, 0)
	if on, off := rankValue(t, heuristic.New(), in, castCourt), rankValue(t, noCrownCasts(), in, castCourt); !nearly(on, off) {
		t.Errorf("as the monarch Court of Locthwain is %.2f, want %.2f as before", on, off)
	}
}

func TestPriceCrownCastsIsOffInBaselineConfig(t *testing.T) {
	if heuristic.BaselineConfig().PriceCrownCasts || !heuristic.DefaultConfig().PriceCrownCasts {
		t.Error("PriceCrownCasts: want on in DefaultConfig and off in BaselineConfig")
	}
}
