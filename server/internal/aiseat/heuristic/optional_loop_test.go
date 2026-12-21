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

// #7049: Ulalek, Fused Atrocity's "you may pay {C}{C}" copies every spell
// and ability its controller controls, copies included, so each payment
// can double the stack. The m3c precon deal at seed 60000 paid fourteen
// times in one turn and built 30,000 copies. The bot declines its own
// "you may pay" once the stack already holds a loop's worth of objects.

const ulalekQuestion = "Ulalek, Fused Atrocity — pay {C}{C} to copy all spells you control, then all other activated and triggered abilities you control?"

// ulalekPayPrompt is Ulalek's pay prompt to seat 0 with `depth` spells on
// the stack, each controlled by seat `spellsOf`.
func ulalekPayPrompt(t *testing.T, p *heuristic.Policy, depth, spellsOf, sourceOf int) string {
	t.Helper()
	const choice = "00000000-0000-4000-8000-000007049000"
	ulalek := creature(cardID(70), sourceOf, "Ulalek, Fused Atrocity", 2, 5)
	items := make([]protocol.StackItemView, depth)
	for i := range items {
		id := fmt.Sprintf("00000000-0000-4000-a000-%012d", 7049000+i)
		items[i] = protocol.StackItemView{ID: id, Kind: "spell", Controller: seatID(spellsOf).String(), SourceCardID: id}
	}
	view := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withTurn(10, 0, "main1"),
		withBattlefield(ulalek),
		withStackItems(items...),
		withChoice(protocol.PendingChoiceView{
			ID: choice, Kind: "pay_unless", Chooser: seatID(0).String(),
			Source: ulalek.InstanceID, Reason: ulalekQuestion, PayCost: "{C}{C}",
		}))
	no, yes := false, true
	in := input(0, view,
		choiceMove(t, 0, choice, "no", map[string]any{"apply": no}),
		choiceMove(t, 0, choice, "yes", map[string]any{"apply": yes}),
	)
	return chose(t, in, decide(t, p, in))
}

func TestOwnMayPayDeclinedOnADeepStack(t *testing.T) {
	p := heuristic.New()
	if got := ulalekPayPrompt(t, p, 20, 0, 0); got != "yes" {
		t.Errorf("20 spells on the stack: %q, want yes (an ordinary may pay is taken)", got)
	}
	if got := ulalekPayPrompt(t, p, 99, 0, 0); got != "yes" {
		t.Errorf("99 spells on the stack: %q, want yes (under the cap)", got)
	}
	if got := ulalekPayPrompt(t, p, 100, 0, 0); got != "no" {
		t.Errorf("100 spells on the stack: %q, want no (the loop is stopped)", got)
	}
	// An opponent's permanent asking is not the bot's loop to stop.
	if got := ulalekPayPrompt(t, p, 100, 0, 1); got != "yes" {
		t.Errorf("100 spells, the prompt's source an opponent's: %q, want yes", got)
	}
	// The switch off keeps paying.
	off := withConfig(func(c *heuristic.Config) { c.StopOptionalLoops = false })
	if got := ulalekPayPrompt(t, off, 100, 0, 0); got != "yes" {
		t.Errorf("100 spells with StopOptionalLoops off: %q, want yes", got)
	}
}
