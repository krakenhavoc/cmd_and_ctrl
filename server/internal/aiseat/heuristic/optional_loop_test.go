package heuristic_test

import (
	"fmt"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// optional_loop_test.go is Config.StopOptionalLoops (optional_loop.go):
// Ondu Spiritdancer under Secret Arcade copies itself, and every copy's
// "you may" is a new prompt from a new source with the same words. The
// precon table at seed 28507 said yes 58 times in one step and never
// finished the turn.

const onduReason = "Ondu Spiritdancer — create a token that's a copy of the enchantment?"

// onduPrompt is the i-th Ondu token's prompt on the given turn: a new
// choice and a new source every time, the same words.
func onduPrompt(t *testing.T, p *heuristic.Policy, turn, i int) string {
	t.Helper()
	choice := fmt.Sprintf("00000000-0000-4000-8000-%012d", 2850700000+turn*1000+i)
	source := fmt.Sprintf("00000000-0000-4000-9000-%012d", 2850700000+turn*1000+i)
	view := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withTurn(turn, 0, "declare_blockers"),
		withChoice(protocol.PendingChoiceView{
			ID: choice, Kind: "trigger_prompt", Chooser: seatID(0).String(),
			Source: source, Reason: onduReason,
		}))
	no, yes := false, true
	in := input(0, view,
		choiceMove(t, 0, choice, "no", map[string]any{"apply": no}),
		choiceMove(t, 0, choice, "yes", map[string]any{"apply": yes}),
	)
	return chose(t, in, decide(t, p, in))
}

func TestOptionalLoopStopsAfterTheCap(t *testing.T) {
	p := heuristic.New()
	for i := 0; i < 25; i++ {
		if got := onduPrompt(t, p, 21, i); got != "yes" {
			t.Fatalf("prompt %d of the turn: %q, want yes (an ordinary may is taken)", i+1, got)
		}
	}
	if got := onduPrompt(t, p, 21, 25); got != "no" {
		t.Fatalf("prompt 26 of the turn: %q, want no (the loop is stopped)", got)
	}
	// A new turn starts the count again.
	if got := onduPrompt(t, p, 22, 0); got != "yes" {
		t.Errorf("first prompt of the next turn: %q, want yes", got)
	}
}

func TestOptionalLoopNotStoppedWithTheSwitchOff(t *testing.T) {
	p := withConfig(func(c *heuristic.Config) { c.StopOptionalLoops = false })
	for i := 0; i < 30; i++ {
		if got := onduPrompt(t, p, 21, i); got != "yes" {
			t.Fatalf("prompt %d with StopOptionalLoops off: %q, want yes", i+1, got)
		}
	}
}
