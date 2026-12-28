package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// extra_turn_loss_test.go — #9676: Chance for Glory, Final Fortune, Last
// Chance and Warrior's Oath give an extra turn and lose the game at its end
// step, so their cast is declined unless that turn can win.

// survive is the Answers Chance for Glory declares.
var survive = []string{"survive"}

func extraTurnLossBlind() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.DeclineExtraTurnLoss = false })
}

// glory is Chance for Glory in the bot's hand, declared by purpose.
func glory(purpose protocol.PurposeView) protocol.CardView {
	c := spell(cardID(20), 0, "Chance for Glory", "{1}{R}{W}")
	c.Purpose = &purpose
	return c
}

// lastChanceTable is seat 1's main phase with its Murder on the stack aimed
// at the bot's Titan, and Chance for Glory, which would save it, in the
// bot's hand beside board.
func lastChanceTable(t *testing.T, purpose protocol.PurposeView, board ...protocol.CardView) aiseat.Input {
	t.Helper()
	g := glory(purpose)
	murder, mi := removal(1, cardID(9), cardID(2))
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(g)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append(append([]protocol.CardView{titan(cardID(2))}, board...), manaLands(7, 0, 100)...)...),
		withStack(murder), withStackItems(mi),
		withTurn(9, 1, "precombat_main"),
	)
	return input(0, v, passMove(0), withMana(castMove(t, 0, g.InstanceID, "Cast Chance for Glory"), "{1}{R}{W}"))
}

// Seed 274011, turn 11: heuristic3 at 47 life cast Chance for Glory as a
// shield and lost the game at its extra turn's end step.
func TestNoExtraTurnThatLosesTheGame(t *testing.T) {
	const cast = "Cast Chance for Glory"
	loses := protocol.PurposeView{LosesAtExtraTurnEnd: true, Answers: &survive}
	in := lastChanceTable(t, loses)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != passIt {
		t.Errorf("with three opponents at 40 chose %q; the extra turn can't win, so the cast loses the game", got)
	}
	if got := chose(t, in, decide(t, extraTurnLossBlind(), in)); got != cast {
		t.Errorf("with the switch off chose %q; the test shows no difference", got)
	}
	// A row that doesn't declare the loss is priced as before.
	in = lastChanceTable(t, protocol.PurposeView{Answers: &survive})
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != cast {
		t.Errorf("without the declared loss chose %q", got)
	}
}

// With the power on board to kill every open opponent in the extra turn,
// the cast is still a candidate: the switch declines only a cast that can't
// win.
func TestExtraTurnThatCanWinIsNotDeclined(t *testing.T) {
	loses := protocol.PurposeView{LosesAtExtraTurnEnd: true, Answers: &survive}
	low := func(in aiseat.Input) aiseat.Input {
		for i := 1; i < len(in.View.Seats); i++ {
			in.View.Seats[i].Life = 3
		}
		return in
	}
	in := low(lastChanceTable(t, loses, creature(cardID(30), 0, "Hill Giant", 3, 3)))
	if on, off := valueOfMove(t, heuristic.New(), in, 1), valueOfMove(t, extraTurnLossBlind(), in, 1); on != off {
		t.Errorf("10 power against 9 life was charged: %.2f on, %.2f off", on, off)
	}
	in = low(lastChanceTable(t, loses))
	if on, off := valueOfMove(t, heuristic.New(), in, 1), valueOfMove(t, extraTurnLossBlind(), in, 1); on >= off {
		t.Errorf("7 power against 9 life was not declined: %.2f on, %.2f off", on, off)
	}
}
