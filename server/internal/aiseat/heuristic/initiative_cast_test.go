package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// initiative_cast_test.go pins Config.PriceInitiativeCasts (#8332,
// crown_cast.go): a permanent whose enters row makes the bot take the
// initiative is priced with it, while the bot doesn't hold it.

func noInitiativeCasts() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceInitiativeCasts = false
	return heuristic.NewWithConfig(cfg)
}

// adventurerWindow is a four-seat precombat main on five lands holding
// Undermountain Adventurer (a 3/4 vigilance for five whose enters row
// takes the initiative) and a vanilla 5/5 for five. holder is the seat
// with the initiative, or -1 for none.
func adventurerWindow(t *testing.T, holder int) (protocol.GameView, []legal.Move) {
	t.Helper()
	adv := creature(cardID(1), 0, "Undermountain Adventurer", 3, 4, keywords("vigilance"))
	adv.ManaCost = "{3}{G}{G}"
	adv.AbilityRows = []protocol.AbilityRowView{
		{Kind: "triggered", Label: "You take the initiative", Enters: true, Purpose: &protocol.PurposeView{TakesInitiative: true}},
	}
	wurm := creature(cardID(2), 0, "Craw Wurm", 5, 5)
	wurm.ManaCost = "{3}{G}{G}"
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(adv, wurm)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(manaLands(5, 0, 100)...),
		withTurn(5, 0, "precombat_main"),
	)
	if holder >= 0 {
		v.Initiative = seatID(holder).String()
	}
	return v, []legal.Move{passMove(0),
		castMove(t, 0, cardID(1), "Cast Undermountain Adventurer"),
		castMove(t, 0, cardID(2), "Cast Craw Wurm"),
	}
}

// Nobody holds the initiative, or an opponent does: the Adventurer takes
// it, and with it the crown #7225 prices an attack by, so it is cast over
// the bigger vanilla body. With the switch off it is a 3/4 and loses.
func TestInitiativeCastPricesTheInitiative(t *testing.T) {
	for _, holder := range []int{-1, 2} {
		v, moves := adventurerWindow(t, holder)
		if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 {
			t.Errorf("initiative at %d: chose %q (%s), want Undermountain Adventurer", holder, moves[i].Label, why)
		}
		if i, why := decideOn(t, noInitiativeCasts(), v, moves...); i != 2 {
			t.Errorf("initiative at %d, switch off: chose %q (%s), want the 5/5 as before", holder, moves[i].Label, why)
		}
	}
}

// The bot holding it already: the cast adds no designation, and the 5/5
// wins.
func TestInitiativeCastIsABodyToTheHolder(t *testing.T) {
	v, moves := adventurerWindow(t, 0)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 2 {
		t.Errorf("holding the initiative chose %q (%s), want the 5/5", moves[i].Label, why)
	}
}

func TestPriceInitiativeCastsIsOffInBaselineConfig(t *testing.T) {
	if heuristic.BaselineConfig().PriceInitiativeCasts || !heuristic.DefaultConfig().PriceInitiativeCasts {
		t.Error("PriceInitiativeCasts: want on in DefaultConfig and off in BaselineConfig")
	}
}
