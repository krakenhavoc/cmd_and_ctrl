package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// venture_hand_row_test.go — #8338: a hand row that discards its card to
// venture (Radiant Solar's) is the room less the card it throws away.

func noHandVentureRows() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceHandVentureRows = false
	return heuristic.NewWithConfig(cfg)
}

// radiantSolar is Radiant Solar in hand, its discard row as the server
// projects it: "{W}, Discard this card: Venture into the dungeon and you
// gain 3 life", declared Ventures 1.
func radiantSolar() protocol.CardView {
	c := creature(cardID(1), 0, "Radiant Solar", 3, 6)
	c.ManaCost = "{5}{W}"
	c.Purpose = &protocol.PurposeView{Ventures: 1}
	c.ZoneAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: "{W}, Discard this card: Venture into the dungeon and you gain 3 life.",
		ManaCost: "{W}", DiscardSelf: true, Purpose: &protocol.PurposeView{Answers: &[]string{"value"}, Ventures: 1},
	}}
	return c
}

func solarInput(t *testing.T, lands int, opts ...seatOpt) (protocol.GameView, []legal.Move) {
	solar := radiantSolar()
	me := append([]seatOpt{withHand(solar)}, opts...)
	v := newView([]protocol.PlayerView{newSeat(0, me...), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(plainsBoard(lands)...), withTurn(5, 0, "precombat_main"))
	return v, []legal.Move{passMove(0), activate(t, 0, solar.InstanceID, "Activate Radiant Solar: discard to venture", nil)}
}

// The issue's case: two lands on turn 5. Off, the discard is the flat
// ActivateBase and the 6-drop goes for a room and 3 life; on, it costs
// the card and the bot passes.
func TestRadiantSolarIsNotDiscardedForAVenture(t *testing.T) {
	v, moves := solarInput(t, 2)
	in := input(0, v, moves...)
	if got := chose(t, in, decide(t, noHandVentureRows(), in)); got != moves[1].Label {
		t.Fatalf("switch off: chose %q, want the old flat discard (the bug)", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != moves[0].Label {
		t.Fatalf("chose %q, want to keep Radiant Solar and pass", got)
	}
}

// The price is the venture less the card: with the card worth nothing
// more to keep than to discard, the room is what is left. Here the
// on-off gap is the room less the flat ActivateBase, less the card.
func TestHandVentureRowIsTheRoomLessTheCard(t *testing.T) {
	v, moves := solarInput(t, 2)
	on := valueOf(t, heuristic.New(), v, 1, moves...)
	cfg := heuristic.DefaultConfig()
	// No dungeon: half the best dungeon's first room, Tomb of
	// Annihilation's 3.5 with the bot above 15 life.
	room := cfg.VentureWeight * 3.5
	if on >= room-0.01 {
		t.Errorf("the discard scored %.2f, want below the room's %.2f: the card is charged", on, room)
	}
	// The same row with no venture declared keeps the generic price.
	noV := radiantSolar()
	noV.ZoneAbilities[0].Purpose = &protocol.PurposeView{Answers: &[]string{"value"}}
	v2 := newView([]protocol.PlayerView{newSeat(0, withHand(noV)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(plainsBoard(2)...), withTurn(5, 0, "precombat_main"))
	if got, want := valueOf(t, heuristic.New(), v2, 1, moves...), valueOf(t, noHandVentureRows(), v2, 1, moves...); got != want {
		t.Errorf("a row declaring no venture scored %.2f with the switch, %.2f without: want them equal", got, want)
	}
}

// A card worth less than the room is still discarded for it: a 0/1 with
// the same row ventures over passing, and scores above the flat price.
func TestACheapCardStillVenturesFromHand(t *testing.T) {
	c := radiantSolar()
	c.Name, c.ManaCost, c.Power, c.Toughness, c.Purpose = "Tiny Scout", "{W}", 0, 1, nil
	v := newView([]protocol.PlayerView{newSeat(0, withHand(c)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(plainsBoard(2)...), withTurn(5, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), activate(t, 0, c.InstanceID, "Activate Tiny Scout: discard to venture", nil)}
	on, off := valueOf(t, heuristic.New(), v, 1, moves...), valueOf(t, noHandVentureRows(), v, 1, moves...)
	if on <= 0 || on <= off {
		t.Errorf("the 0/1's venture scored %.2f, %.2f off: want above passing and the flat price", on, off)
	}
}
