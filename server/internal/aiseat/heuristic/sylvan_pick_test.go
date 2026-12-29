package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sylvan_pick_test.go covers Config.PriceSylvanPick (#7302). The judged
// window itself is pinned by the suite (issue7302_sylvan_test.go).

func sylvanFlat() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.PriceSylvanPick = false
	return c
}

func handForest(id string) protocol.CardView {
	c := land(id, 0)
	c.Name = "Forest"
	c.TypeLine = "Basic Land — Forest"
	c.KnownByYou = true
	return c
}

// sylvanPick is seat 0's draw step on `sources` lands holding `old` from
// before the turn and the three `drawn`, asked to name two of the drawn.
func sylvanPick(t *testing.T, sources int, old []protocol.CardView, drawn [3]protocol.CardView) (protocol.GameView, []legal.Move) {
	t.Helper()
	const id = "sylvan-pick"
	seat := newSeat(0, withLife(36), withHand(append(append([]protocol.CardView{}, old...), drawn[:]...)...))
	seat.LandDropsPerTurn = 1
	v := newView([]protocol.PlayerView{seat, newSeat(1)},
		withTurn(9, 0, "draw"), withBattlefield(lands(sources)...),
		withChoice(protocol.PendingChoiceView{
			ID: id, Kind: "choose_cards", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(), Count: 2,
			Reason: "Sylvan Library — choose two cards drawn this turn", Options: drawn[:], ChooseMin: 2, ChooseMax: 2,
		}))
	var moves []legal.Move
	for i := range drawn {
		for j := i + 1; j < len(drawn); j++ {
			moves = append(moves, choiceMove(t, 0, id, drawn[i].Name+"+"+drawn[j].Name,
				map[string]any{"card_ids": []string{drawn[i].InstanceID, drawn[j].InstanceID}}))
		}
	}
	return v, moves
}

func TestSylvanLibraryNamesTheSpareLands(t *testing.T) {
	forestA, forestB, forestC := handForest(cardID(301)), handForest(cardID(302)), handForest(cardID(303))
	smash := protocol.CardView{
		InstanceID: cardID(310), Name: "Smash to Smithereens", TypeLine: "Instant", ManaCost: "{1}{R}",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true,
	}
	cases := []struct {
		name string
		old  []protocol.CardView
		want string
	}{
		// A Forest from before the turn is the land drop: both drawn
		// Forests are spare.
		{"a land already in hand", []protocol.CardView{forestC}, "Forest+Forest"},
		// With none, the Forest kept free is the land drop.
		{"no land in hand", nil, "Forest+Smash to Smithereens"},
	}
	for _, tc := range cases {
		v, moves := sylvanPick(t, 3, tc.old, [3]protocol.CardView{forestA, smash, forestB})
		in := input(0, v, moves...)
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != tc.want {
			t.Errorf("%s: named %q, want %q", tc.name, got, tc.want)
		}
		if got := chose(t, in, decide(t, heuristic.NewWithConfig(sylvanFlat()), in)); !strings.Contains(got, "Smash to Smithereens") {
			t.Errorf("%s: sylvanflat named %q, want the spell", tc.name, got)
		}
	}
}

// TestSylvanLibraryPaysForOneLandDrop: asked about a Forest with another in
// hand and one land drop, the bot puts it back; the last one it may buy.
func TestSylvanLibraryPaysForOneLandDrop(t *testing.T) {
	const id = "sylvan-keep"
	for _, tc := range []struct {
		name  string
		cfg   heuristic.Config
		lands int
		want  string
	}{
		{"two Forests", heuristic.DefaultConfig(), 2, "Put it on top"},
		{"one Forest", heuristic.DefaultConfig(), 1, "Pay 4 life"},
		{"two Forests, sylvanflat", sylvanFlatKeep(), 2, "Pay 4 life"},
	} {
		var hand []protocol.CardView
		for i := range tc.lands {
			hand = append(hand, handForest(cardID(301+i)))
		}
		seat := newSeat(0, withLife(36), withHand(hand...))
		seat.LandDropsPerTurn = 1
		v := newView([]protocol.PlayerView{seat, newSeat(1)},
			withTurn(9, 0, "draw"), withBattlefield(lands(6)...),
			withChoice(protocol.PendingChoiceView{
				ID: id, Kind: "confirm", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(), Count: 1,
				Reason: "Sylvan Library — Forest: pay 4 life to keep it?", AcceptLabel: "Pay 4 life", DeclineLabel: "Put it on top",
				LifeCost: 4, AcceptKeepsCard: true,
			}))
		yes := choiceMove(t, 0, id, "Pay 4 life", map[string]any{"apply": true})
		yes.Cost = payLife(4)
		in := input(0, v, yes, choiceMove(t, 0, id, "Put it on top", map[string]any{"apply": false}))
		if got := chose(t, in, decide(t, heuristic.NewWithConfig(tc.cfg), in)); got != tc.want {
			t.Errorf("%s: chose %q, want %q", tc.name, got, tc.want)
		}
	}
}
