package heuristic_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// xlife_offer_test.go covers Config.OfferXLifeSteps (#6711): the bot names
// the X values worth announcing for Toxic Deluge, and casts the smallest
// that removes what the sweep is for.

func toxicDeluge(id string) protocol.CardView {
	return protocol.CardView{
		InstanceID: id, Name: "Toxic Deluge", TypeLine: "Sorcery", ManaCost: "{2}{B}",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true,
		AdditionalCost: &protocol.AdditionalCostView{DemandsX: true},
		Purpose:        &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "minus", AmountIsX: true}},
	}
}

func delugeCast(t *testing.T, id string, x int) legal.Move {
	lo, hi := 1, 33
	return legal.Move{
		Type: legal.TypeCastSpell, Player: seatID(0), Kind: legal.KindCast,
		Label: "Cast Toxic Deluge for X", Source: uuid.MustParse(id),
		Params: mustJSON(t, map[string]any{"instance_id": id, "from_zone": "hand", "x_value": x}),
		Value:  &legal.MoveValue{Kind: legal.ValueX, Min: &lo, Max: &hi},
	}
}

// D 5003 sw, seq 1012: at 34 life against a board whose largest
// toughness is 5, the bot paid 20 life for the Deluge.
func TestTheDelugeIsCastAtTheSmallestXThatDoesTheJob(t *testing.T) {
	deluge := toxicDeluge(cardID(1))
	board := append(lands(3),
		creature(cardID(40), 1, "Big", 5, 5), creature(cardID(41), 1, "Small", 2, 2),
		creature(cardID(42), 2, "Mid", 3, 3), creature(cardID(43), 3, "Wall", 0, 5))
	v := newView([]protocol.PlayerView{newSeat(0, withLife(34), withHand(deluge)), newSeat(1), newSeat(2), newSeat(3)},
		withTurn(9, 0, "precombat_main"), withBattlefield(board...))
	in := input(0, v)

	offer := heuristic.New().XOffer(in)
	if offer == nil {
		t.Fatal("XOffer is nil with the switch on")
	}
	got := offer(uuid.MustParse(cardID(1)), 1, 33)
	if len(got) != 3 || got[0] != 2 || got[1] != 3 || got[2] != 5 {
		t.Errorf("XOffer named %v, want the board's toughnesses [2 3 5]", got)
	}
	if other := offer(uuid.MustParse(cardID(40)), 1, 33); other != nil {
		t.Errorf("XOffer named %v for a card that is not a pay-X-life sweep", other)
	}

	in = input(0, v, passMove(0), delugeCast(t, cardID(1), 33), delugeCast(t, cardID(1), 2),
		delugeCast(t, cardID(1), 3), delugeCast(t, cardID(1), 5))
	d, err := heuristic.New().Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if d.Index != 4 {
		t.Errorf("chose move %d (%s), want the Deluge at X=5", d.Index, d.Reason)
	}

	off := heuristic.DefaultConfig()
	off.OfferXLifeSteps = false
	off.PriceCastEdictX = false    // and #8951's, the hook's third
	off.PriceCycledPayoffs = false // and #8753's, its fourth
	off.PriceBoundX = false        // and #9783's, its fifth
	// #8259: the hook also serves StealAtCheapestX, so with this switch
	// alone off it is there and names nothing for the Deluge.
	if offer := heuristic.NewWithConfig(off).XOffer(input(0, v)); offer == nil || offer(uuid.MustParse(cardID(1)), 1, 33) != nil {
		t.Error("XOffer names X values for the Deluge with the switch off")
	}
	off.StealAtCheapestX = false
	// #8946: and EnergyXDrawsToRoom.
	off.EnergyXDrawsToRoom = false
	if heuristic.NewWithConfig(off).XOffer(input(0, v)) != nil {
		t.Error("XOffer is not nil with all its switches off")
	}
}
