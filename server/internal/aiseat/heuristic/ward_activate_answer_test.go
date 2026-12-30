package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ward_activate_answer_test.go is #10223 (data175): Config.ActivateReadsWardAnswer.
// In seed 17510200 (round 10) the bot activated Bounty Board at Valgavoth,
// Harrower of Souls ("Ward—Pay 2 life") and then declined the 2 life, three
// times in the game.

const bountyActivate = "Bounty Board: {1}, {T}: Put a bounty counter on target creature. targeting Valgavoth"

// bountyBoard is Bounty Board as the view shows it: one activated row.
func bountyBoard() protocol.CardView {
	b := artifact(cardID(7), 0, "Bounty Board")
	b.ManaCost = "{3}"
	b.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: "{1}, {T}: Put a bounty counter on target creature. Activate only as a sorcery."}}
	return b
}

// bountyPrompt is the ward's confirm for Bounty Board's ability on the stack.
func bountyPrompt(t *testing.T, life int) aiseat.Input {
	board := bountyBoard()
	return wardPrompt(t, life, protocol.StackItemView{Kind: "activated", SourceCardID: board.InstanceID,
		Label: "Bounty Board — put a bounty counter on target creature"},
		func(v *protocol.GameView) {
			v.Battlefield.Cards = append(v.Battlefield.Cards, board)
			v.Battlefield.Count++
		})
}

// bountyTable is the window before it: the bot on `life` with Bounty Board
// and seven lands, Valgavoth on seat 1's board.
func bountyTable(t *testing.T, life int) aiseat.Input {
	board := bountyBoard()
	act := activateMove(t, 0, board.InstanceID, bountyActivate,
		&legal.MoveCost{Mana: "{1}"}, cardTarget(cardID(1)))
	in := handTable(land(cardID(60), 0), []protocol.CardView{wardedValgavoth(), board}, act, onStep("precombat_main"))
	in.View.Seats[0].Life = life
	return in
}

// The activation is made exactly when the bot would pay the ward it meets.
func TestAnActivationAtALifeWardAgreesWithItsAnswer(t *testing.T) {
	answers := map[bool]int{}
	activated := map[bool]int{}
	for _, life := range []int{2, 3, 4, 6, 8, 12, 20, 40} {
		prompt := bountyPrompt(t, life)
		pays := chose(t, prompt, decide(t, heuristic.New(), prompt)) == paysWard
		answers[pays]++
		in := bountyTable(t, life)
		got := chose(t, in, decide(t, heuristic.New(), in))
		activated[got == bountyActivate]++
		if got == bountyActivate && !pays {
			t.Errorf("at %d life: activated at Valgavoth, then declines its ward", life)
		}
	}
	if len(answers) != 2 {
		t.Errorf("one ward answer at every life: %v", answers)
	}
	if activated[true] == 0 {
		t.Errorf("never activated, even where the ward is paid: the test shows nothing")
	}
	// Off, the ability is activated at a life where the ward is declined.
	off := withConfig(func(c *heuristic.Config) { c.ActivateReadsWardAnswer = false })
	shown := false
	for _, life := range []int{2, 3, 4, 6, 8, 12, 20, 40} {
		prompt := bountyPrompt(t, life)
		if chose(t, prompt, decide(t, off, prompt)) == paysWard {
			continue
		}
		in := bountyTable(t, life)
		shown = shown || chose(t, in, decide(t, off, in)) == bountyActivate
	}
	if !shown {
		t.Errorf("with the switch off it is never activated into a declined ward; the test shows no difference")
	}
}
