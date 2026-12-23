package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// shock_target_test.go is Config.ShockPayNeedsTarget (#3615 judged36,
// judged-f3b96acc-115-s0): on turn 1 Hallowed Fountain paid 2 life to
// enter untapped for Path to Exile, with no creature on the table.

func shockPick(t *testing.T, p *heuristic.Policy, hand []protocol.CardView, board []protocol.CardView) string {
	t.Helper()
	v := newView([]protocol.PlayerView{newSeat(0, withLife(40), withHand(hand...)), newSeat(1)},
		withTurn(1, 0, "precombat_main"), withBattlefield(board...),
		withChoice(protocol.PendingChoiceView{
			ID: payLifeChoiceID, Kind: "entry_pay_life", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
			Count: 1, Source: cardID(50), PayCost: "2 life",
		}))
	in := input(0, v, payLifeMoves(t, 2)...)
	return chose(t, in, decide(t, p, in))
}

// pathToExile is a one-mana removal instant whose target set, as the
// server stamps it, is empty or holds the creature given.
func pathToExile(targets ...string) protocol.CardView {
	c := spell(cardID(21), 0, "Path to Exile", "{W}")
	c.TargetMode = "creature"
	c.LegalTargets = &protocol.LegalTargetsView{Min: 1, Max: 1, Cards: targets}
	return c
}

func TestShocklandEntersTappedForRemovalWithNoTarget(t *testing.T) {
	hand := []protocol.CardView{pathToExile(), fiveDrop(cardID(22))}
	if got := shockPick(t, heuristic.New(), hand, nil); got != "enter tapped" {
		t.Errorf("Path to Exile with no creature on the table: chose %q, want enter tapped", got)
	}
	off := withConfig(func(c *heuristic.Config) { c.ShockPayNeedsTarget = false })
	if got := shockPick(t, off, hand, nil); got != "pay" {
		t.Errorf("with the switch off chose %q: the test no longer shows the difference", got)
	}
}

// With a creature to exile, the removal still pays for the untapped mana.
func TestShocklandStillPaysForRemovalWithATarget(t *testing.T) {
	elf := creature(cardID(30), 1, "Llanowar Elves", 1, 1)
	hand := []protocol.CardView{pathToExile(elf.InstanceID)}
	if got := shockPick(t, heuristic.New(), hand, []protocol.CardView{elf}); got != "pay" {
		t.Errorf("Path to Exile with an opposing creature: chose %q, want pay", got)
	}
}
