package heuristic

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
)

// wipe_outs_window_internal_test.go — #8470 on #6658's judged window: a
// turn-3 Day of Judgment on a 1/1 and a 3/2 at 40 life, against full
// hands (judged-d33b07ff-591-s1). Its board price sits just under the
// whole reserve, so the window shows the outs at work in both directions.

// toldDeck is the seat's own cards in sight in the window, plus `wipes`
// more wipes and fillers, so that the library holds `wipes` of them.
func toldDeck(st *state, wipes int) []aiseat.DeckCard {
	seen := map[string]int{}
	add := func(name string) { seen[name]++ }
	for _, c := range st.seat.Hand.Cards {
		add(c.Name)
	}
	for _, c := range st.seat.Graveyard.Cards {
		add(c.Name)
	}
	for _, c := range st.seat.Command.Cards {
		add(c.Name)
	}
	for _, c := range st.view.Battlefield.Cards {
		if c.Owner == st.me && !c.IsToken {
			add(c.Name)
		}
	}
	var deck []aiseat.DeckCard
	for name, n := range seen {
		deck = append(deck, aiseat.DeckCard{Name: name, Count: n, Wipe: name == "Day of Judgment"})
	}
	lib := st.seat.Library.Count
	deck = append(deck,
		aiseat.DeckCard{Name: "Spare Wrath", ManaValue: 4, Wipe: true, Count: wipes},
		aiseat.DeckCard{Name: "Filler", ManaValue: 3, Count: lib - wipes})
	return deck
}

func decideTold(t *testing.T, cfg Config, wipes int) (string, float64) {
	t.Helper()
	in := loadStrengthInput(t, "judged-d33b07ff-591-s1")
	p := NewWithConfig(cfg)
	st := p.newState(in)
	p.SetOwnDeck(uuid.MustParse(st.me), toldDeck(st, wipes))
	share := p.newState(in).wipeOutsShare(cfg)
	d, err := p.Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	return in.Moves[d.Index].Label, share
}

func TestWipeOutsOnTheTurnThreeDayOfJudgment(t *testing.T) {
	// Two wipes left, as esper-control holds after this one: the reserve
	// keeps about 96% and the bot still waits, as without the switch.
	if got, share := decideTold(t, DefaultConfig(), 2); got != "Pass priority" || share >= 1 || share < 0.9 {
		t.Errorf("two outs: chose %q at share %.3f, want to keep Day of Judgment at 0.9–1", got, share)
	}
	off := DefaultConfig()
	off.WipeReserveCountsOuts = false
	if got, share := decideTold(t, off, 2); got != "Pass priority" || share != 1 {
		t.Errorf("switch off: chose %q at share %.3f, want to keep it at 1", got, share)
	}
	// A deck with a dozen wipes still to draw spends this one: its next
	// two draws find another about a quarter of the time.
	if got, share := decideTold(t, DefaultConfig(), 12); got != "Cast Day of Judgment" || share > 0.8 {
		t.Errorf("twelve outs: chose %q at share %.3f, want Day of Judgment cast", got, share)
	}
	if got, _ := decideTold(t, off, 12); got != "Pass priority" {
		t.Errorf("switch off, twelve outs: chose %q, want to keep it", got)
	}
}
