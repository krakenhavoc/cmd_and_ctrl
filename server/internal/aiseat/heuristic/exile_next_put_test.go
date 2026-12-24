package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// nextPutPick asks Winter's exile pick over yard, with Winter on the
// battlefield, and returns the label of the set chosen.
func nextPutPick(t *testing.T, on bool, yard []protocol.CardView, sets ...[]protocol.CardView) string {
	t.Helper()
	cfg := heuristic.DefaultConfig()
	cfg.ExileKeepsNextPut = on
	winter := creature(cardID(90), 0, "Winter, Cynical Opportunist", 2, 5)
	ch := libraryChoice(exilePutID, winterExileReason, 0, len(yard), yard...)
	ch.Source = winter.InstanceID
	v := newView([]protocol.PlayerView{newSeat(0, withGraveyard(yard...)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append(lands(5), winter)...), withTurn(9, 0, "end"), withChoice(ch))
	moves := []legal.Move{choiceMove(t, 0, exilePutID, "choose nothing", ids())}
	for _, set := range sets {
		label, picked := "choose", []string{}
		for _, c := range set {
			label += " " + c.Name
			picked = append(picked, c.InstanceID)
		}
		moves = append(moves, choiceMove(t, 0, exilePutID, label, ids(picked...)))
	}
	in := input(0, v, moves...)
	return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

func yardCard(n int, name, typeLine, cost string) protocol.CardView {
	return protocol.CardView{InstanceID: cardID(n), Name: name, Owner: seatID(0).String(),
		TypeLine: typeLine, ManaCost: cost, KnownByYou: true}
}

// Four cards put the 4/4 now and leave four types for the 6/6 next turn;
// the whole graveyard puts the 6/6 now and nothing after it
// (judged-75806b65-877-s1).
func TestExileKeepsNextPut(t *testing.T) {
	small := []protocol.CardView{
		yardCard(10, "Forest", "Basic Land — Forest", ""),
		yardCard(11, "Whisper", "Sorcery", "{1}{B}"),
		yardCard(12, "Stone", "Artifact", "{2}"),
		creature(cardID(13), 0, "Shepherd", 4, 4),
	}
	rest := []protocol.CardView{
		yardCard(14, "Swamp", "Basic Land — Swamp", ""),
		yardCard(15, "Ritual", "Instant", "{B}"),
		yardCard(16, "Uprising", "Enchantment", "{2}{G}"),
		creature(cardID(17), 0, "Titan", 6, 6),
	}
	yard := append(append([]protocol.CardView{}, small...), rest...)
	const wantSmall, wantAll = "choose Forest Whisper Stone Shepherd",
		"choose Forest Whisper Stone Shepherd Swamp Ritual Uprising Titan"
	if got := nextPutPick(t, true, yard, yard, small); got != wantSmall {
		t.Errorf("on: chose %q, want %q", got, wantSmall)
	}
	if got := nextPutPick(t, false, yard, yard, small); got != wantAll {
		t.Errorf("off: chose %q, want %q", got, wantAll)
	}
	// Guard: with only three types left there is no next put, so the best
	// permanent is still worth the whole graveyard.
	short := append(append([]protocol.CardView{}, small...), rest[0], rest[1], rest[3])
	if got, want := nextPutPick(t, true, short, short, small), "choose Forest Whisper Stone Shepherd Swamp Ritual Titan"; got != want {
		t.Errorf("three types left: chose %q, want %q", got, want)
	}
}
