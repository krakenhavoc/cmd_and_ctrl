package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_on_top_test.go is #7331's Config.LandOnTopByReach: a land a
// surveil would keep on top is priced by what it brings within reach.

// surveilLand is seat 0's surveil 1 of a Swamp in its own main phase,
// with onBoard lands out and hand in hand, and its two answers.
func surveilLand(t *testing.T, onBoard int, hand ...protocol.CardView) (*testing.T, func(*heuristic.Policy) string) {
	const choiceID = "choice-surveil-reach"
	swamp := manaLand(cardID(10), 0, "Swamp", "Basic Land — Swamp", "{B}")
	var bf []protocol.CardView
	for i := 0; i < onBoard; i++ {
		bf = append(bf, land(cardID(100+i), 0))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)},
		withBattlefield(bf...), withTurn(9, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: choiceID, Kind: "surveil", Chooser: seatID(0).String(), Count: 1,
			Reason: "Surveil 1", Options: []protocol.CardView{swamp},
		}))
	in := input(0, v)
	in.Moves = append(in.Moves,
		choiceMove(t, 0, choiceID, "keep all on top", map[string]any{"top_order": []string{cardID(10)}, "graveyard": []string{}}),
		choiceMove(t, 0, choiceID, "all to graveyard", map[string]any{"top_order": []string{}, "graveyard": []string{cardID(10)}}))
	return t, func(p *heuristic.Policy) string { return chose(t, in, decide(t, p, in)) }
}

// judged39's `judged-7adec31c-825-s0`: six lands out and a ten-mana
// Ancient Stone Idol in hand. The Idol is out of reach whatever this
// draw is, so the Swamp goes; with the switch off any uncastable card
// in hand kept it, as before.
func TestSurveilBinsALandThatBringsNothingWithinReach(t *testing.T) {
	idol := spell(cardID(20), 0, "Ancient Stone Idol", "{10}")
	_, pick := surveilLand(t, 6, idol)
	if got := pick(heuristic.New()); got != "all to graveyard" {
		t.Errorf("chose %q, want the Swamp binned", got)
	}
	off := heuristic.DefaultConfig()
	off.LandOnTopByReach = false
	if got := pick(heuristic.NewWithConfig(off)); got != "keep all on top" {
		t.Errorf("switch off chose %q, want the Swamp kept as before", got)
	}
	if heuristic.BaselineConfig().LandOnTopByReach {
		t.Fatal("baseline must price a land on top as before #7331")
	}
}

// A card two lands short keeps the land; so do few lands, and
// judged33's three lands in hand on a four-land board count toward
// LandsWanted, so there a fifth goes.
func TestSurveilKeepsTheLandACardLacks(t *testing.T) {
	for _, tc := range []struct {
		name    string
		onBoard int
		hand    []protocol.CardView
		want    string
	}{
		{"an eight-drop on six lands", 6, []protocol.CardView{spell(cardID(20), 0, "Eight", "{8}")}, "keep all on top"},
		{"a nine-drop on six lands", 6, []protocol.CardView{spell(cardID(20), 0, "Nine", "{9}")}, "all to graveyard"},
		{"three lands out", 3, nil, "keep all on top"},
		{"four out, three in hand", 4, []protocol.CardView{
			land(cardID(30), 0), land(cardID(31), 0), land(cardID(32), 0), spell(cardID(20), 0, "Six", "{6}"),
		}, "all to graveyard"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, pick := surveilLand(t, tc.onBoard, tc.hand...)
			if got := pick(heuristic.New()); got != tc.want {
				t.Errorf("chose %q, want %q", got, tc.want)
			}
		})
	}
}
