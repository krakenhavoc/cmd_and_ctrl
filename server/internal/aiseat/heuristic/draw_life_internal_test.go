package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #8385: Champion of Dusk's X life.

// championAtLife is championInput with the Champion declaring the life
// it loses beside its draw, and the bot on `life`.
func championAtLife(t *testing.T, keep, life int) aiseat.Input {
	t.Helper()
	in := championInput(t, keep)
	me := in.Seat.String()
	for i := range in.View.Seats {
		s := &in.View.Seats[i]
		if s.ID != me {
			continue
		}
		s.Life = life
		for j := range s.Hand.Cards {
			if c := &s.Hand.Cards[j]; c.Name == "Champion of Dusk" {
				c.Purpose = &protocol.PurposeView{DrawsCounted: drawsSubtypeYouControl, DrawCountSubtype: "Vampire", DrawLosesLife: true}
			}
		}
	}
	return in
}

func TestChampionOfDuskPaysTheLifeItLoses(t *testing.T) {
	off := DefaultConfig()
	off.PriceDrawLife = false
	// Beside three Vampires it draws four and loses four.
	on40, ps, _, _ := championValue(t, DefaultConfig(), championAtLife(t, 3, 40))
	off40, _, _, _ := championValue(t, off, championAtLife(t, 3, 40))
	if !ps.drawLosesLife {
		t.Fatal("the Champion's declaration is not read")
	}
	if on40 >= off40 {
		t.Errorf("at 40 life: %.2f with the life priced, want less than %.2f free", on40, off40)
	}
	on8, _, _, _ := championValue(t, DefaultConfig(), championAtLife(t, 3, 8))
	if off40-on40 >= off40-on8 {
		t.Errorf("four life should cost more at 8 (%.2f) than at 40 (%.2f)", off40-on8, off40-on40)
	}
	// At 4 life the four cards kill it.
	if on4, _, _, _ := championValue(t, DefaultConfig(), championAtLife(t, 3, 4)); on4 > suicideValue/2 {
		t.Errorf("at 4 life beside three Vampires: %.2f, want the loss of the game", on4)
	}
	if off4, _, _, _ := championValue(t, off, championAtLife(t, 3, 4)); off4 <= 0 {
		t.Errorf("switch off: %.2f at 4 life, want the free price as before", off4)
	}
	if !DefaultConfig().PriceDrawLife || BaselineConfig().PriceDrawLife {
		t.Error("want PriceDrawLife on in DefaultConfig, off in BaselineConfig")
	}
}
