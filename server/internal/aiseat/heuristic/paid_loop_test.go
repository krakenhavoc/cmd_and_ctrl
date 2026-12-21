package heuristic_test

import (
	"fmt"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// paid_loop_test.go is Config.StopPaidLoops (optional_loop.go, #7049):
// Ulalek, Fused Atrocity's {C}{C} copies every spell and ability the bot
// has on the stack, each copied cascade casts another Eldrazi that asks
// again, and each yes doubles the stack. The m3c precon table at seed
// 60000 paid it fourteen times on turn 10 (29,967 items) and stalled.

const (
	ulalekID     = "00000000-0000-4000-8000-000000070490"
	ulalekReason = "Ulalek, Fused Atrocity — pay {C}{C} to copy all spells you control, then all other activated and triggered abilities you control?"
)

// ulalekPrompt is the i-th Ulalek payment of the turn with own items of
// the bot's (and opp of an opponent's) already on the stack.
func ulalekPrompt(t *testing.T, p *heuristic.Policy, turn, i, own, opp int) string {
	t.Helper()
	choice := fmt.Sprintf("00000000-0000-4000-8100-%012d", 6000000+turn*1000+i)
	var items []protocol.StackItemView
	for k := 0; k < own+opp; k++ {
		seat := 0
		if k >= own {
			seat = 1
		}
		items = append(items, protocol.StackItemView{
			ID: fmt.Sprintf("item-%d-%d-%d", turn, i, k), Kind: "triggered_ability",
			Controller: seatID(seat).String(), SourceCardID: ulalekID,
		})
	}
	view := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withTurn(turn, 0, "precombat_main"),
		withBattlefield(creature(ulalekID, 0, "Ulalek, Fused Atrocity", 2, 5)),
		withStackItems(items...),
		withChoice(protocol.PendingChoiceView{
			ID: choice, Kind: "pay_unless", Chooser: seatID(0).String(),
			Source: ulalekID, Reason: ulalekReason, PayCost: "{C}{C}",
		}))
	no, yes := false, true
	in := input(0, view,
		choiceMove(t, 0, choice, "no", map[string]any{"apply": no}),
		choiceMove(t, 0, choice, "yes", map[string]any{"apply": yes}),
	)
	return chose(t, in, decide(t, p, in))
}

func TestPaidLoopStopsOnADeepOwnStack(t *testing.T) {
	p := heuristic.New()
	// The seed-60000 growth: 5 → 11 → 20 → 33 → 64.
	for i, own := range []int{5, 11, 20} {
		if got := ulalekPrompt(t, p, 10, i, own, 0); got != "yes" {
			t.Fatalf("payment %d with %d of my items on the stack: %q, want yes", i+1, own, got)
		}
	}
	if got := ulalekPrompt(t, p, 10, 3, 33, 0); got != "no" {
		t.Fatalf("payment 4 with 33 of my items on the stack: %q, want no (the copies add nothing)", got)
	}
	// An opponent's items are not the bot's loop.
	if got := ulalekPrompt(t, p, 11, 0, 3, 60); got != "yes" {
		t.Errorf("payment with 3 of mine and 60 of an opponent's: %q, want yes", got)
	}
}

func TestPaidLoopStopsAfterTheCap(t *testing.T) {
	p := heuristic.New()
	for i := 0; i < 25; i++ {
		if got := ulalekPrompt(t, p, 10, i, 2, 0); got != "yes" {
			t.Fatalf("payment %d of the turn on a shallow stack: %q, want yes", i+1, got)
		}
	}
	if got := ulalekPrompt(t, p, 10, 25, 2, 0); got != "no" {
		t.Fatalf("payment 26 of the turn: %q, want no (the loop is stopped)", got)
	}
	if got := ulalekPrompt(t, p, 11, 0, 2, 0); got != "yes" {
		t.Errorf("first payment of the next turn: %q, want yes", got)
	}
}

func TestPaidLoopNotStoppedWithTheSwitchOff(t *testing.T) {
	p := withConfig(func(c *heuristic.Config) { c.StopPaidLoops = false })
	for i, own := range []int{5, 11, 20, 33, 64, 124} {
		if got := ulalekPrompt(t, p, 10, i, own, 0); got != "yes" {
			t.Fatalf("payment %d with StopPaidLoops off (%d on the stack): %q, want yes", i+1, own, got)
		}
	}
}
