package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// look_at_top_test.go is #3615 data52 (Config.PriceLookAtTop): a
// look_at_top order ("look at the top N cards of your library, then put
// them back in any order": Ponder, Index, Sensei's Divining Top, Spy
// Network) leaves the best next draw on top. No branch read the kind,
// so every answer tied at zero and "leave the order alone" won (data52's
// Spy Network, seed 7560606 B, turn 4).

// lookAtTopMoves are the enumerator's answers to Ponder's prompt over
// cards, top first: leave the order alone, then each other card pulled
// to the top.
func lookAtTopMoves(t *testing.T, cards ...protocol.CardView) []legal.Move {
	t.Helper()
	ids := make([]string, len(cards))
	for i := range cards {
		ids[i] = cards[i].InstanceID
	}
	moves := []legal.Move{choiceMove(t, 0, "ponder", "leave the order alone", map[string]any{"top_order": ids})}
	for i := 1; i < len(cards); i++ {
		order := []string{ids[i]}
		for j := range ids {
			if j != i {
				order = append(order, ids[j])
			}
		}
		moves = append(moves, choiceMove(t, 0, "ponder", "put "+cards[i].Name+" on top", map[string]any{"top_order": order}))
	}
	return moves
}

func TestLookAtTopPutsTheWantedDrawOnTop(t *testing.T) {
	own := func(id, name, typ, cost string) protocol.CardView {
		return protocol.CardView{InstanceID: id, Name: name, TypeLine: typ, ManaCost: cost,
			Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true}
	}
	plains := own(cardID(1), "Plains", "Basic Land — Plains", "")
	island := own(cardID(2), "Island", "Basic Land — Island", "")
	divination := own(cardID(3), "Divination", "Sorcery", "{2}{U}")
	cards := []protocol.CardView{plains, island, divination}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(ownIslands(100, 10)...),
		withTurn(9, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "ponder", Kind: "look_at_top", Chooser: seatID(0).String(),
			Reason:  "Ponder — look at the top three cards of your library, then put them back in any order",
			Options: cards,
		}))
	in := input(0, v, lookAtTopMoves(t, cards...)...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "put Divination on top" {
		t.Errorf("chose %q, want Divination on top: ten lands are out and the hand is empty", got)
	}
	off := heuristic.DefaultConfig()
	off.PriceLookAtTop = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "leave the order alone" {
		t.Errorf("PriceLookAtTop off chose %q, want the enumerator's first (the test no longer shows the difference)", got)
	}
}

// A land short of mana is the draw it wants: two lands out and a
// four-drop in hand, the Plains goes on top over a second spell.
func TestLookAtTopPutsALandOnTopWhenShort(t *testing.T) {
	own := func(id, name, typ, cost string) protocol.CardView {
		return protocol.CardView{InstanceID: id, Name: name, TypeLine: typ, ManaCost: cost,
			Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true}
	}
	opt := own(cardID(1), "Opt", "Instant", "{U}")
	plains := own(cardID(2), "Plains", "Basic Land — Plains", "")
	hand := spell(cardID(9), 0, "Sphinx", "{2}{U}{U}")
	cards := []protocol.CardView{opt, plains}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand)), newSeat(1)},
		withBattlefield(ownIslands(100, 2)...),
		withTurn(3, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "ponder", Kind: "look_at_top", Chooser: seatID(0).String(), Reason: "Ponder", Options: cards,
		}))
	in := input(0, v, lookAtTopMoves(t, cards...)...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "put Plains on top" {
		t.Errorf("chose %q, want the Plains: two lands out and a four-drop in hand", got)
	}
}

func TestPriceLookAtTopSwitch(t *testing.T) {
	if heuristic.BaselineConfig().PriceLookAtTop || !heuristic.DefaultConfig().PriceLookAtTop {
		t.Error("want PriceLookAtTop on in DefaultConfig and off in BaselineConfig")
	}
}
