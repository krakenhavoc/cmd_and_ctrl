package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// reveal_drain_top_test.go is #7953's Config.TopCardsFeedRevealDrain
// (reveal_drain_top.go): with Yuriko, the Tiger's Shadow's reveal and
// drain likely next turn, the card the bot leaves second from the top is
// the one she reveals, so the expensive one goes there.

func revealDrainFree() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.TopCardsFeedRevealDrain = false
	return heuristic.NewWithConfig(c)
}

func yurikoOnBoard() protocol.CardView {
	return creature(cardID(50), 0, "Yuriko, the Tiger's Shadow", 1, 3, func(c *protocol.CardView) {
		c.TypeLine = "Legendary Creature — Human Ninja"
		c.ManaCost = "{1}{U}{B}"
		c.AbilityRows = append(c.AbilityRows, protocol.AbilityRowView{
			Kind: "triggered", Label: "Reveal the top card of your library",
			Purpose: &protocol.PurposeView{RevealsTopDrains: true},
		})
	})
}

// brainstormOrder is Brainstorm's order prompt over Orochi Soul-Reaver and
// Swiftfoot Boots, with Yuriko out, six Islands and the opponent's board.
func brainstormOrder(t *testing.T, opp ...protocol.CardView) aiseat.Input {
	t.Helper()
	orochi := protocol.CardView{InstanceID: cardID(1), Name: "Orochi Soul-Reaver", TypeLine: "Creature — Snake Ninja Rogue", ManaCost: "{5}{B}", Power: 5, Toughness: 4, Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true}
	boots := protocol.CardView{InstanceID: cardID(2), Name: "Swiftfoot Boots", TypeLine: "Artifact — Equipment", ManaCost: "{2}", Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true}
	board := append(ownIslands(100, 6), yurikoOnBoard())
	board = append(board, opp...)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(orochi, boots)), newSeat(1)},
		withBattlefield(board...),
		withTurn(6, 0, "end"),
		withChoice(protocol.PendingChoiceView{
			ID: "bs", Kind: "put_in_library", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
			Reason:    "Brainstorm — put two cards from your hand on top of your library — in what order? (the first is on top)",
			Placement: "top", Options: []protocol.CardView{orochi, boots},
		}))
	return input(0, v,
		choiceMove(t, 0, "bs", "Orochi first", map[string]any{"top_order": []string{orochi.InstanceID, boots.InstanceID}, "bottom": []string{}}),
		choiceMove(t, 0, "bs", "Boots first", map[string]any{"top_order": []string{boots.InstanceID, orochi.InstanceID}, "bottom": []string{}}),
	)
}

// The opponent has no creature, so Yuriko connects: Orochi goes second,
// for 6 from the opponent, and the draw takes the Boots.
func TestBrainstormLeavesOrochiSecondForYuriko(t *testing.T) {
	in := brainstormOrder(t)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Boots first" {
		t.Errorf("the heuristic chose %q, want Orochi second for Yuriko's reveal", got)
	}
	if got := chose(t, in, decide(t, revealDrainFree(), in)); got != "Orochi first" {
		t.Errorf("with TopCardsFeedRevealDrain off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// A blocker that stops Yuriko (tapped now, it untaps first) leaves the
// order to the next draw.
func TestBrainstormOrderIgnoresABlockedYuriko(t *testing.T) {
	bear := creature(cardID(60), 1, "Grizzly Bears", 2, 2, func(c *protocol.CardView) { c.Tapped = true })
	in := brainstormOrder(t, bear)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Orochi first" {
		t.Errorf("the heuristic chose %q with Yuriko blocked, want the best draw first", got)
	}
}
