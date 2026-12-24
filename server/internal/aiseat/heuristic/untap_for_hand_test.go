package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// untap_for_hand_test.go is Config.UntapForHand (#7634) at the prompt:
// Frantic Search's "untap up to three lands" with four of the bot's lands
// and one opposing land tapped, and a card in hand.

func untapBoard(t *testing.T, hand protocol.CardView, mine ...protocol.CardView) aiseat.Input {
	t.Helper()
	theirs := manaLand(cardID(19), 1, "Island", "Basic Land — Island", "{U}")
	options := append([]protocol.CardView{theirs}, mine...)
	for i := range options {
		options[i].Tapped = true
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand)), newSeat(1)},
		withBattlefield(options...), withTurn(6, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{ID: "untap", Kind: "choose_cards", Chooser: seatID(0).String(),
			Options: options, ChooseMax: 3, ChooseDestination: "untap"}))
	in := input(0, v)
	answer := func(label string, ids ...string) {
		in.Moves = append(in.Moves, choiceMove(t, 0, "untap", label, map[string]any{"card_ids": ids}))
	}
	answer("nothing")
	answer("the first three", cardID(10), cardID(11), cardID(12))
	answer("the last three", cardID(11), cardID(12), cardID(13))
	answer("the last two", cardID(12), cardID(13))
	return in
}

func forestAt(id int) protocol.CardView {
	return manaLand(cardID(id), 0, "Forest", "Basic Land — Forest", "{G}")
}

func untapOff() heuristic.Config {
	cfg := heuristic.DefaultConfig()
	cfg.UntapForHand = false
	return cfg
}

// The Island is the last land tapped and the hand holds {2}{U}.
func TestUntapsTheLandTheHandNeeds(t *testing.T) {
	drop := creature(cardID(30), 0, "Blue Drop", 3, 3)
	drop.ManaCost = "{2}{U}"
	in := untapBoard(t, drop, forestAt(10), forestAt(11), forestAt(12),
		manaLand(cardID(13), 0, "Island", "Basic Land — Island", "{U}"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "the last three" {
		t.Errorf("chose %q, want the set with the Island", got)
	}
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(untapOff()), in)); got != "the first three" {
		t.Errorf("UntapForHand off chose %q, want the first full set", got)
	}

	// And the enumerator is told: the Island first, two Forests to make
	// up the three, then the bot's other land, the opponent's last.
	order := heuristic.New().UntapPrice(in)
	if order == nil {
		t.Fatal("no order for an open untap prompt")
	}
	price := func(id int) float64 { return order(legal.TargetCandidate{ID: uuid.MustParse(cardID(id))}) }
	first := 0
	for _, id := range []int{10, 11, 12, 13} {
		if price(id) >= 2 {
			first++
		}
		if id != 13 && price(id) >= price(13) {
			t.Errorf("the Forest %d is priced %.0f, the Island %.0f", id, price(id), price(13))
		}
		if price(id) <= price(19) {
			t.Errorf("the bot's land %d is priced %.0f, an opponent's %.0f", id, price(id), price(19))
		}
	}
	if first != 3 {
		t.Errorf("%d lands are named, want the three the prompt allows", first)
	}
	if heuristic.NewWithConfig(untapOff()).UntapPrice(in) != nil {
		t.Error("UntapForHand off must keep the prompt's order")
	}
}

// A colour the hand does not need moves nothing, and a full set still
// beats a smaller one that holds the land it does need.
func TestUntapForHandKeepsTheFullSet(t *testing.T) {
	green := creature(cardID(30), 0, "Green Drop", 3, 3)
	green.ManaCost = "{2}{G}"
	in := untapBoard(t, green, forestAt(10), forestAt(11), forestAt(12),
		manaLand(cardID(13), 0, "Island", "Basic Land — Island", "{U}"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "the first three" {
		t.Errorf("chose %q, want the first three lands", got)
	}
	blue := creature(cardID(30), 0, "Blue Drop", 3, 3)
	blue.ManaCost = "{2}{U}"
	in = untapBoard(t, blue, forestAt(10), forestAt(11), forestAt(12),
		manaLand(cardID(13), 0, "Island", "Basic Land — Island", "{U}"))
	in.Moves = append(in.Moves[:2:2], in.Moves[3]) // no full set with the Island on offer
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "the first three" {
		t.Errorf("chose %q, want three lands over two", got)
	}
}

// No untap prompt open, no order.
func TestUntapPriceOnlyAtAnUntapPrompt(t *testing.T) {
	in := untapBoard(t, creature(cardID(30), 0, "Drop", 1, 1), forestAt(10), forestAt(11), forestAt(12), forestAt(13))
	in.View.PendingChoices[0].ChooseDestination = ""
	if heuristic.New().UntapPrice(in) != nil {
		t.Error("an order for a prompt that untaps nothing")
	}
}

func TestUntapForHandIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().UntapForHand || heuristic.BaselineConfig().UntapForHand {
		t.Error("UntapForHand is on in DefaultConfig and off in BaselineConfig")
	}
}
