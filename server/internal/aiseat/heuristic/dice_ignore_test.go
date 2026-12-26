package heuristic_test

import (
	"strconv"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// dice_ignore_test.go is Config.PriceDiceIgnore (dice_ignore.go, #8112):
// in seed 8087200's round 4, under Probability Flux on City of the Daleks,
// heuristic2 rolled a chaos and a blank and ignored the chaos, die 1.

// diceIgnoreAnswers asks seat 0 the engine's question about roller's dice,
// one answer per roll labelled as game/dice_roll.go labels it, and returns
// the label chosen with the switch on and with it off.
func diceIgnoreAnswers(t *testing.T, roller int, dice string, rolls ...string) (now, off string) {
	t.Helper()
	in := diceIgnoreQuestion(t, roller, dice, rolls...)
	old := withConfig(func(c *heuristic.Config) { c.PriceDiceIgnore = false })
	return chose(t, in, decide(t, heuristic.New(), in)), chose(t, in, decide(t, old, in))
}

// diceIgnoreInput is seat 0's own planar dice question.
func diceIgnoreInput(t *testing.T, rolls ...string) aiseat.Input {
	t.Helper()
	return diceIgnoreQuestion(t, 0, "planar dice", rolls...)
}

// diceIgnoreQuestion is the engine's question to seat 0 about roller's dice.
func diceIgnoreQuestion(t *testing.T, roller int, dice string, rolls ...string) aiseat.Input {
	t.Helper()
	opts := make([]protocol.PickOptionView, len(rolls))
	for i, r := range rolls {
		opts[i] = protocol.PickOptionView{Label: "Ignore the " + r + " (die " + strconv.Itoa(i+1) + ")"}
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withTurn(4, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "ignore", Kind: "option_pick", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
			Reason:      "Probability Flux — Seat" + strconv.Itoa(roller) + " rolled " + strconv.Itoa(len(rolls)) + " " + dice + ". Choose one of those rolls to ignore.",
			PickOptions: opts,
		}))
	moves := make([]protocol.LegalMoveView, len(opts))
	for i, o := range opts {
		moves[i] = choiceMove(t, 0, "ignore", o.Label, map[string]any{"option_index": i})
	}
	return input(0, v, moves...)
}

// The seed-8087200 dice: the chaos is kept, so the blank is ignored. With
// the switch off die 1, the chaos, is ignored.
func TestDiceIgnoreKeepsThePlanarChaos(t *testing.T) {
	now, off := diceIgnoreAnswers(t, 0, "planar dice", "chaos", "blank")
	if now != "Ignore the blank (die 2)" {
		t.Errorf("the heuristic chose %q, want the blank ignored and the chaos kept", now)
	}
	if off != "Ignore the chaos (die 1)" {
		t.Errorf("with PriceDiceIgnore off the heuristic chose %q; the test no longer shows the difference", off)
	}
}

// A blank and a planeswalk are equal to a bot that doesn't price planes,
// so the first answer stands, as before.
func TestDiceIgnoreLeavesBlankAgainstPlaneswalk(t *testing.T) {
	now, _ := diceIgnoreAnswers(t, 0, "planar dice", "planeswalk", "blank")
	if now != "Ignore the planeswalk (die 1)" {
		t.Errorf("the heuristic chose %q, want today's first answer", now)
	}
}

// A numbered die: the lowest is ignored.
func TestDiceIgnoreDropsTheLowestNumber(t *testing.T) {
	if now, _ := diceIgnoreAnswers(t, 0, "d20", "3", "17"); now != "Ignore the 3 (die 1)" {
		t.Errorf("the heuristic chose %q, want the 3 ignored", now)
	}
	now, off := diceIgnoreAnswers(t, 0, "d20", "17", "3")
	if now != "Ignore the 3 (die 2)" {
		t.Errorf("the heuristic chose %q, want the 3 ignored", now)
	}
	if off != "Ignore the 17 (die 1)" {
		t.Errorf("with PriceDiceIgnore off the heuristic chose %q; the test no longer shows the difference", off)
	}
}

// Someone else's dice keep today's answer.
func TestDiceIgnoreReadsOnlyItsOwnRoll(t *testing.T) {
	now, _ := diceIgnoreAnswers(t, 1, "planar dice", "chaos", "blank")
	if now != "Ignore the chaos (die 1)" {
		t.Errorf("the heuristic chose %q for another seat's roll, want today's first answer", now)
	}
}
