package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// extra_turn_crack_test.go is Config.ExtraTurnSkipsCrackBack (#8283).

// withOwnTurnNext queues an extra turn for seat 0 and names it next.
func withOwnTurnNext(v *protocol.GameView) {
	zero := 0
	v.Turn.NextSeat = &zero
	v.Turn.ExtraTurns = []int{0}
}

// crackBoard's fliers stay home at 2 and 6 life against seat 2's two
// fliers. With the bot's own extra turn next they untap before seat 2
// takes a turn, so the attack costs nothing at home.
func TestAttackerSwingsBeforeItsOwnExtraTurn(t *testing.T) {
	for _, life := range []int{2, 6} {
		v, moves := crackBoard(t, life)
		in := input(0, v, moves...)
		if d := decideWith(t, in, nil); !strings.Contains(chose(t, in, d), "Pass") {
			t.Fatalf("life %d, no extra turn: decided %q (%s); the board no longer keeps the fliers home", life, chose(t, in, d), d.Reason)
		}
		withOwnTurnNext(&v)
		in = input(0, v, moves...)
		d := decideWith(t, in, nil)
		if got := chose(t, in, d); !strings.Contains(got, "Attack") {
			t.Errorf("life %d, own extra turn next: decided %q (%s); want an attack", life, got, d.Reason)
		}
		off := decideWith(t, in, func(c *heuristic.Config) { c.ExtraTurnSkipsCrackBack = false })
		if got := chose(t, in, off); !strings.Contains(got, "Pass") {
			t.Errorf("life %d, switch off: decided %q (%s); the test no longer shows the difference", life, got, off.Reason)
		}
	}
}

// An opponent's extra turn next is no reason to drop the reserve.
func TestAnOpponentsExtraTurnKeepsTheCrackBack(t *testing.T) {
	v, moves := crackBoard(t, 2)
	two := 2
	v.Turn.NextSeat = &two
	v.Turn.ExtraTurns = []int{2}
	in := input(0, v, moves...)
	if d := decideWith(t, in, nil); !strings.Contains(chose(t, in, d), "Pass") {
		t.Fatalf("decided %q (%s); seat 2 swings next, so the fliers stay home", chose(t, in, d), d.Reason)
	}
}

func TestExtraTurnSkipsCrackBackIsOnByDefault(t *testing.T) {
	if !heuristic.DefaultConfig().ExtraTurnSkipsCrackBack || heuristic.BaselineConfig().ExtraTurnSkipsCrackBack {
		t.Fatal("ExtraTurnSkipsCrackBack wants on in DefaultConfig and off in BaselineConfig")
	}
}
