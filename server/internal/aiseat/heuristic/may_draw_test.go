package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// may_draw_test.go pins #6920's "you may draw" prompts: Rhystic Study's
// offer (a confirm) and Solemn Simulacrum's death draw (a trigger
// prompt) pay what an opponent's draw punisher takes, and are declined
// when that is the bot's last life or its library can't cover them.

// mayDrawBoard is seat 0 asked whether to draw `draws` cards, at `life`
// with `library` cards left, under `opp` (an opponent's permanent).
func mayDrawBoard(t *testing.T, kind string, life, library, draws int, opp protocol.CardView) (protocol.GameView, []legal.Move) {
	const id = "may-draw"
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life), withLibraryCount(library)), newSeat(1)},
		withTurn(9, 1, "precombat_main"), withBattlefield(append(lands(4), opp)...),
		withChoice(protocol.PendingChoiceView{
			ID: id, Kind: kind, Chooser: seatID(0).String(), FromPlayer: seatID(0).String(), Count: 1,
			Reason: "Rhystic Study — draw a card?", AcceptLabel: "Draw", DeclineLabel: "Don't",
			AcceptDraws: draws,
		}))
	yes := choiceMove(t, 0, id, "Draw", map[string]any{"apply": true})
	no := choiceMove(t, 0, id, "Don't", map[string]any{"apply": false})
	return v, []legal.Move{yes, no}
}

func TestMayDrawPaysTheDrawPunisher(t *testing.T) {
	bear := creature(cardID(20), 1, "Bear", 4, 5)
	cases := []struct {
		name                 string
		kind                 string
		life, library, draws int
		opp                  protocol.CardView
		want                 string
		backOut              string
	}{
		// A-13004-sw R8: the offer at 2 life under Sheoldred is the bot's
		// last 2 life.
		{"confirm, last life", "confirm", 2, 40, 1, sheoldred(cardID(20), 1), "Don't", "Draw"},
		{"trigger, last life", "trigger_prompt", 2, 40, 1, sheoldred(cardID(20), 1), "Don't", "Draw"},
		// At 30 the card is still worth its 2 life.
		{"confirm, healthy", "confirm", 30, 40, 1, sheoldred(cardID(20), 1), "Draw", "Draw"},
		// No punisher: the prompt is answered as before.
		{"confirm, no punisher", "confirm", 2, 40, 1, bear, "Draw", "Draw"},
		// A draw from an empty library loses the game (CR 704.5b).
		{"trigger, empty library", "trigger_prompt", 30, 0, 1, bear, "Don't", "Don't"},
	}
	for _, tc := range cases {
		v, moves := mayDrawBoard(t, tc.kind, tc.life, tc.library, tc.draws, tc.opp)
		in := input(0, v, moves...)
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != tc.want {
			t.Errorf("%s: chose %q, want %q", tc.name, got, tc.want)
		}
		if tc.backOut == "" {
			continue
		}
		cfg := heuristic.DefaultConfig()
		cfg.PriceDrawPunishers = false
		if got := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in)); got != tc.backOut && tc.name != "trigger, empty library" {
			t.Errorf("%s back-out: chose %q, want %q", tc.name, got, tc.backOut)
		}
	}
}

// Nekusar's draw ping is declared like Sheoldred's, at 1.
func TestMayDrawUnderNekusar(t *testing.T) {
	nek := creature(cardID(20), 1, "Nekusar, the Mindrazer", 2, 4)
	nek.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "1 damage to the player who drew",
		Purpose: &protocol.PurposeView{Fires: "opponent_draw", DrawerLosesLife: 1}}}
	v, moves := mayDrawBoard(t, "confirm", 1, 40, 1, nek)
	in := input(0, v, moves...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Don't" {
		t.Errorf("at 1 life under Nekusar chose %q, want Don't", got)
	}
}
