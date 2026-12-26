package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// initiative_rows_test.go pins Config.PriceInitiativeRows (#8338,
// initiative_rows.go): a spell or an activated row that makes the bot take
// the initiative is priced with it, while the bot doesn't hold it.

func noInitiativeRows() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceInitiativeRows = false
	return heuristic.NewWithConfig(cfg)
}

// underdarkWindow is a four-seat precombat main on five lands holding
// Explore the Underdark (two basics onto the battlefield tapped, then the
// initiative) and a vanilla 3/3 for four. holder is the seat with the
// initiative, or -1 for none.
func underdarkWindow(t *testing.T, holder int) (protocol.GameView, []legal.Move) {
	t.Helper()
	etu := sorcery(cardID(1), 0, "Explore the Underdark", "{4}{G}",
		&protocol.PurposeView{SearchesLibrary: true, Lands: 2, TakesInitiative: true})
	bear := creature(cardID(2), 0, "Trained Armodon", 3, 3)
	bear.ManaCost = "{1}{G}{G}{G}"
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(etu, bear)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(manaLands(5, 0, 100)...),
		withTurn(5, 0, "precombat_main"),
	)
	if holder >= 0 {
		v.Initiative = seatID(holder).String()
	}
	return v, []legal.Move{passMove(0),
		castMove(t, 0, cardID(1), "Cast Explore the Underdark"),
		castMove(t, 0, cardID(2), "Cast Trained Armodon"),
	}
}

// Nobody holds the initiative, or an opponent does: Explore the Underdark
// is its two lands with the crown on top, and is cast over the 3/3. With
// the switch off it is two lands, and the 3/3 is cast as before.
func TestInitiativeSpellPricesTheInitiative(t *testing.T) {
	for _, holder := range []int{-1, 2} {
		v, moves := underdarkWindow(t, holder)
		on, off := valueOf(t, heuristic.New(), v, 1, moves...), valueOf(t, noInitiativeRows(), v, 1, moves...)
		if on <= off+1 {
			t.Errorf("initiative at %d: Explore the Underdark scored %.2f, %.2f off; want the crown on top", holder, on, off)
		}
		if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 {
			t.Errorf("initiative at %d: chose %q (%s), want Explore the Underdark", holder, moves[i].Label, why)
		}
		if i, why := decideOn(t, noInitiativeRows(), v, moves...); i != 2 {
			t.Errorf("initiative at %d, switch off: chose %q (%s), want the 3/3 as before", holder, moves[i].Label, why)
		}
	}
}

// The bot holding it already: the spell takes no designation, and the 3/3
// is cast. The venture into Undercity a retake causes is
// initiative_retake_test.go's, held off here.
func TestInitiativeSpellIsNothingToTheHolder(t *testing.T) {
	v, moves := underdarkWindow(t, 0)
	on, off := valueOf(t, noInitiativeRetakes(), v, 1, moves...), valueOf(t, noInitiativeRows(), v, 1, moves...)
	if on != off {
		t.Errorf("holding the initiative: Explore the Underdark scored %.2f, %.2f off; want the same", on, off)
	}
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 2 {
		t.Errorf("holding the initiative chose %q (%s), want the 3/3", moves[i].Label, why)
	}
}

// Dungeoneer's Pack's sacrifice row was the flat ActivateBase; it is now
// the crown it takes, and nothing more to the holder.
func TestInitiativeRowPricesTheInitiative(t *testing.T) {
	pack := artifact(cardID(3), 0, "Dungeoneer's Pack")
	label := "{2}, {T}, Sacrifice this artifact: You take the initiative, gain 3 life, draw a card, and create a Treasure token. Activate only as a sorcery."
	pack.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: label,
		ManaCost: "{2}", TapCost: true, SorcerySpeed: true, Purpose: &protocol.PurposeView{TakesInitiative: true}}}
	for _, holder := range []int{-1, 0} {
		v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
			withBattlefield(append(swamps(4, 40), pack)...), withTurn(5, 0, "precombat_main"))
		if holder >= 0 {
			v.Initiative = seatID(holder).String()
		}
		moves := []legal.Move{passMove(0), activateMove(t, 0, pack.InstanceID, "Dungeoneer's Pack: "+label, nil)}
		on, off := valueOf(t, noInitiativeRetakes(), v, 1, moves...), valueOf(t, noInitiativeRows(), v, 1, moves...)
		if holder < 0 && on <= off+1 {
			t.Errorf("Dungeoneer's Pack scored %.2f, %.2f off: want the crown in place of ActivateBase", on, off)
		}
		if holder == 0 && on != off {
			t.Errorf("holding the initiative: Dungeoneer's Pack scored %.2f, %.2f off; want the same", on, off)
		}
	}
}

func TestPriceInitiativeRowsIsOffInBaselineConfig(t *testing.T) {
	if heuristic.BaselineConfig().PriceInitiativeRows || !heuristic.DefaultConfig().PriceInitiativeRows {
		t.Error("PriceInitiativeRows: want on in DefaultConfig and off in BaselineConfig")
	}
}
