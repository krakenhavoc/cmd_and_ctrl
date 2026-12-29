package heuristic_test

import "testing"

// #9895: Necrogoyf's "at the beginning of each player's upkeep, that
// player discards a card" is the bot's own discard on its own upkeep:
// beside Phyrexian Arena's draw it draws first with a card in hand and
// discards first with none. On another player's turn the discard is
// theirs, and the declared order stands.
func TestTriggerOrderReadsNecrogoyfOnTheBotsOwnUpkeep(t *testing.T) {
	arena := pendingTrig{label: "Phyrexian Arena — draw a card, lose 1 life",
		text:   "At the beginning of your upkeep, you draw a card and lose 1 life.",
		source: permanent(cardID(58), "Phyrexian Arena", "Enchantment")}
	goyf := pendingTrig{label: "Necrogoyf — that player discards a card",
		text:   "At the beginning of each player's upkeep, that player discards a card.",
		source: creature(cardID(59), 0, "Necrogoyf", 3, 4)}
	for held, want := range []string{"0,1", "1,0"} {
		in := triggerOrderInput(t, 40, goyf, arena)
		in.View.Seats[0].Hand.Count = held
		if got := orderChosen(t, nil, in); got != want {
			t.Errorf("own turn, %d cards in hand: resolved %s, want %s", held, got, want)
		}
		in = triggerOrderInput(t, 40, goyf, arena)
		in.View.Seats[0].Hand.Count = held
		in.View.Turn.ActiveSeat = 1
		if got := orderChosen(t, nil, in); got != "0,1" {
			t.Errorf("another player's turn, %d cards in hand: resolved %s, want the declared 0,1", held, got)
		}
	}
}
