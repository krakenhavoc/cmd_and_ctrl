package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// clash_value_test.go is Config.PriceClashKeep (clash_value.go): data51's
// all-heuristic replays left every clashed card on top, a land on a
// ten-land board with a full hand among them (seed 7543050, turn 14,
// Revive the Fallen).

func clashView(rc protocol.RevealedCardView, question string) protocol.GameView {
	return newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(ownIslands(100, 10)...),
		withTurn(14, 0, "precombat_main"),
		func(v *protocol.GameView) {
			v.Reveals = []protocol.RevealView{
				{Seq: 1, Turn: 14, Seat: 1, Reason: "Clash", From: "library", Cards: []protocol.RevealedCardView{{Name: "Deluge of Doom", ManaCost: "{2}{B}{B}", TypeLine: "Sorcery"}}},
				{Seq: 2, Turn: 14, Seat: 0, Reason: "Clash", From: "library", Cards: []protocol.RevealedCardView{rc}},
			}
		},
		withChoice(protocol.PendingChoiceView{
			ID: "clash", Kind: "option_pick", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
			Reason: question,
			PickOptions: []protocol.PickOptionView{
				{Label: "Leave it on top of your library"},
				{Label: "Put it on the bottom of your library"},
			},
		}))
}

func clashAnswers(t *testing.T, v protocol.GameView) (now, off string) {
	t.Helper()
	in := input(0, v,
		choiceMove(t, 0, "clash", "top", map[string]any{"option_index": 0}),
		choiceMove(t, 0, "clash", "bottom", map[string]any{"option_index": 1}),
	)
	old := withConfig(func(c *heuristic.Config) { c.PriceClashKeep = false })
	return chose(t, in, decide(t, heuristic.New(), in)), chose(t, in, decide(t, old, in))
}

// The seed-7543050 board: ten lands out, Sunken Ruins revealed. It goes
// to the bottom; with the switch off it stays on top.
func TestClashBottomsALandTheBotDoesNotNeed(t *testing.T) {
	now, off := clashAnswers(t, clashView(protocol.RevealedCardView{Name: "Sunken Ruins", TypeLine: "Land"},
		"Clash — you revealed Sunken Ruins. Where do you put it?"))
	if now != "bottom" {
		t.Errorf("the heuristic chose %q for an eleventh land, want it on the bottom", now)
	}
	if off != "top" {
		t.Errorf("with PriceClashKeep off the heuristic chose %q; the test no longer shows the difference", off)
	}
}

// A card worth drawing stays on top, also when the question tells the bot
// what the other clasher did first (CR 701.30c).
func TestClashKeepsACardWorthDrawing(t *testing.T) {
	now, _ := clashAnswers(t, clashView(protocol.RevealedCardView{Name: "Emperor Mihail II", ManaCost: "{1}{U}{U}", TypeLine: "Legendary Creature — Merfolk Noble"},
		"Clash — you revealed Emperor Mihail II. Where do you put it? (seat 1 left Deluge of Doom on top of their library.)"))
	if now != "top" {
		t.Errorf("the heuristic chose %q, want Emperor Mihail II kept on top", now)
	}
}
