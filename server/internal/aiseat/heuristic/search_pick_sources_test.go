package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// search_pick_sources_test.go pins Config.SearchPickCountsEarlier
// (#8412): a search that takes two lands in one pick counts the first
// as a source when it prices the second.

func searchPickAlone() *heuristic.Policy {
	off := heuristic.DefaultConfig()
	off.SearchPickCountsEarlier = false
	return heuristic.NewWithConfig(off)
}

// harrowPick is a Harrow-style pending search with a move for every pair
// of the options, labelled "take A B".
func harrowPick(t *testing.T, seat protocol.PlayerView, bf []protocol.CardView, options ...protocol.CardView) aiseat.Input {
	t.Helper()
	const choiceID = "harrow"
	v := newView([]protocol.PlayerView{seat, newSeat(1)},
		withBattlefield(bf...), withTurn(2, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: choiceID, Kind: "search_library", Chooser: seatID(0).String(),
			Reason: "Harrow — put up to two basic lands onto the battlefield", Options: options,
		}))
	in := input(0, v)
	for i := range options {
		for j := i + 1; j < len(options); j++ {
			in.Moves = append(in.Moves, choiceMove(t, 0, choiceID, "take "+options[i].Name+" "+options[j].Name,
				map[string]any{"card_ids": []string{options[i].InstanceID, options[j].InstanceID}}))
		}
	}
	return in
}

// data103, seed 10310500, seat 1 (otc-desert-bloom), round 2: Harrow
// with Temple of Triumph and a Forest out, Hazezon {R}{G}{W} in the
// command zone and a hand of red and white spells beside a Mountain. It
// took Forest Forest, the second Forest priced as the second green
// source when the first made it the third.
func TestATwoLandSearchCountsTheFirstLandForTheSecond(t *testing.T) {
	seat := newSeat(0, withHand(
		sorcery(cardID(1), 0, "Thrilling Discovery", "{R}{W}", nil),
		spell(cardID(2), 0, "Thrill of Possibility", "{1}{R}"),
		spell(cardID(3), 0, "Abrade", "{1}{R}"),
		manaLand(cardID(4), 0, "Mountain", "Basic Land — Mountain", "{R}"),
	))
	seat.Command = protocol.ZoneView{Kind: "command", Count: 1, Cards: []protocol.CardView{
		creature(cardID(998), 0, "Hazezon, Shaper of Sand", 3, 3, func(c *protocol.CardView) {
			c.ManaCost, c.IsCommander = "{R}{G}{W}", true
		}),
	}}
	bf := []protocol.CardView{
		tappedCard(manaLand(cardID(20), 0, "Temple of Triumph", "Land", "{R|W}")),
		tappedCard(manaLand(cardID(21), 0, "Forest", "Basic Land — Forest", "{G}")),
	}
	in := harrowPick(t, seat, bf,
		manaLand(cardID(10), 0, "Forest", "Basic Land — Forest", "{G}"),
		manaLand(cardID(11), 0, "Forest", "Basic Land — Forest", "{G}"),
		manaLand(cardID(12), 0, "Plains", "Basic Land — Plains", "{W}"),
		manaLand(cardID(13), 0, "Mountain", "Basic Land — Mountain", "{R}"),
	)
	got := chose(t, in, decide(t, heuristic.New(), in))
	if got == "take Forest Forest" {
		t.Errorf("chose %q, want two different colours (#8412)", got)
	}
	if got := chose(t, in, decide(t, searchPickAlone(), in)); got != "take Forest Forest" {
		t.Errorf("SearchPickCountsEarlier off chose %q, want data103's Forest Forest", got)
	}
}

// A one-land search is the same with the switch on or off.
func TestAOneLandSearchIsUnchangedByCountingEarlierPicks(t *testing.T) {
	seat := newSeat(0, withHand(
		spell(cardID(2), 0, "Thrill of Possibility", "{1}{R}"),
	))
	bf := []protocol.CardView{
		manaLand(cardID(21), 0, "Forest", "Basic Land — Forest", "{G}"),
	}
	in := searchFor(t, seat, bf,
		manaLand(cardID(10), 0, "Forest", "Basic Land — Forest", "{G}"),
		manaLand(cardID(13), 0, "Mountain", "Basic Land — Mountain", "{R}"),
	)
	on, off := decide(t, heuristic.New(), in), decide(t, searchPickAlone(), in)
	if a, b := chose(t, in, on), chose(t, in, off); a != b || a != "take Mountain" {
		t.Errorf("one-land search: on chose %q, off %q, want Mountain both", a, b)
	}
}
