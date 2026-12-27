package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// untap_after_cast_test.go is Config.UntapWaitsForCast (#7627, bot68's
// seed 6810000, turn 8): Tezzeret the Seeker's +1 untapped an untapped
// Thought Vessel "before the cast", and the cast then tapped the rocks.

// seekerBeforeCast is seat 0's main phase with the Seeker on 5, an
// untapped Thought Vessel, an exile in hand at an opposing God, and,
// with ring, a tapped Sol Ring the +1 can pick.
func seekerBeforeCast(t *testing.T, ring bool) aiseat.Input {
	t.Helper()
	row := protocol.ActivatedAbilityView{Index: 0, Ref: "own:0", Label: seekerRow, SorcerySpeed: true, LoyaltyCost: loyaltyp(1),
		Purpose: &protocol.PurposeView{UntapsTargets: true}}
	w := walker(cardID(1), 5, row)
	w.Name = "Tezzeret the Seeker"
	vessel := artifact(cardID(3), 0, "Thought Vessel")
	god := creature(cardID(4), 1, "Purphoros", 6, 5, keywords("indestructible"))
	unmaking := cardID(20)
	board := append([]protocol.CardView{w, vessel, god}, manaLands(3, 0, 100)...)
	moves := []legal.Move{passMove(0),
		loyaltyMove(t, w, 0, 1, "Tezzeret +1"),
		loyaltyMove(t, w, 0, 1, "Tezzeret +1 targeting Thought Vessel", cardTarget(vessel.InstanceID)),
	}
	if ring {
		sol := tappedCard(artifact(cardID(2), 0, "Sol Ring"))
		board = append(board, sol)
		moves = append(moves, loyaltyMove(t, w, 0, 1, "Tezzeret +1 targeting Sol Ring", cardTarget(sol.InstanceID)))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(myUnmaking(unmaking))), newSeat(1)},
		withBattlefield(board...), withTurn(8, 0, "precombat_main"))
	v.Turn.PriorityHolder = 0
	moves = append(moves, castMove(t, 0, unmaking, "Unmake the God", cardTarget(god.InstanceID)))
	return input(0, v, moves...)
}

func seekerNoHold(c *heuristic.Config) { c.HoldInstantRemoval = false }

func TestSeekerUntapWaitsForTheCast(t *testing.T) {
	in := seekerBeforeCast(t, false)
	if got := chose(t, in, decideWith(t, in, seekerNoHold)); got != "Unmake the God" {
		t.Errorf("with nothing tapped the heuristic chose %q, want the cast first", got)
	}
	off := func(c *heuristic.Config) { seekerNoHold(c); c.UntapWaitsForCast = false }
	if got := chose(t, in, decideWith(t, in, off)); got == "Unmake the God" {
		t.Error("with UntapWaitsForCast off the cast still goes first; the test no longer shows the difference")
	}
}

// Guard: a tapped Sol Ring the +1 untaps may pay for the cast, so the
// plus still goes first.
func TestSeekerUntapsATappedRockBeforeTheCast(t *testing.T) {
	in := seekerBeforeCast(t, true)
	if got := chose(t, in, decideWith(t, in, seekerNoHold)); got != "Tezzeret +1 targeting Sol Ring" {
		t.Errorf("with a tapped Sol Ring the heuristic chose %q, want the +1 at it first", got)
	}
}
