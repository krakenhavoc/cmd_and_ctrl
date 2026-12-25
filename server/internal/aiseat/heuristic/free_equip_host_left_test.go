package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// free_equip_host_left_test.go: bot114. #2777 caps a free activation at
// once a turn, and Lightning Greaves' Equip {0} is one. Seed 11400304,
// seat 1, turn 8: the Greaves were on Adeline, Adeline died in combat,
// and after combat the equip onto Lyra Dawnbringer was priced as a second
// free activation, below passing. The Greaves stayed unattached through
// three opponents' turns.

// greavesAfterCombat is the bot's board: Lyra, the Greaves unattached,
// and Adeline still on the battlefield or gone.
func greavesAfterCombat(t *testing.T, adelineAlive bool, step string) aiseat.Input {
	cards := []protocol.CardView{
		creature(cardID(1), 0, "Lyra Dawnbringer", 5, 5, keywords("flying", "first strike", "lifelink")),
		liveGreaves(cardID(4)),
		creature(cardID(20), 1, "Grizzly Bears", 2, 2),
		land(cardID(10), 0),
	}
	moves := []legal.Move{equipOnto(t, cardID(4), cardID(1), "Lyra")}
	if adelineAlive {
		cards = append(cards, creature(cardID(3), 0, "Adeline, Resplendent Cathar", 3, 4, keywords("vigilance"), commander()))
		moves = append(moves, equipOnto(t, cardID(4), cardID(3), "Adeline"))
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withBattlefield(cards...), withTurn(8, 0, step))
	return input(0, v, append([]legal.Move{passMove(0)}, moves...)...)
}

// firstGreavesOntoAdeline makes the turn's first free equip, onto
// Adeline, and checks the policy chose it.
func firstGreavesOntoAdeline(t *testing.T, p *heuristic.Policy) {
	t.Helper()
	in := greavesAfterCombat(t, true, "precombat_main")
	// Only the equip onto Adeline is offered, so the first window's pick
	// is the one the log had.
	in.Moves = []legal.Move{passMove(0), equipOnto(t, cardID(4), cardID(3), "Adeline")}
	if got := chose(t, in, decide(t, p, in)); got != "Equip onto Adeline" {
		t.Fatalf("first window: the bot chose %q, want the Greaves onto Adeline", got)
	}
}

func TestFreeEquipIsMadeAgainOnceItsHostHasLeft(t *testing.T) {
	p := heuristic.New()
	firstGreavesOntoAdeline(t, p)
	// Adeline died in combat; the Greaves are unattached.
	after := greavesAfterCombat(t, false, "postcombat_main")
	if got := chose(t, after, decide(t, p, after)); got != "Equip onto Lyra" {
		t.Errorf("after combat the bot chose %q: Adeline left, so the Greaves' equip onto Lyra is no repeat", got)
	}

	// Off, the second free equip of the turn is priced below passing.
	c := heuristic.DefaultConfig()
	c.FreeEquipAfterHostLeaves = false
	off := heuristic.NewWithConfig(c)
	firstGreavesOntoAdeline(t, off)
	after = greavesAfterCombat(t, false, "postcombat_main")
	if got := chose(t, after, decide(t, off, after)); got != passMove(0).Label {
		t.Errorf("with FreeEquipAfterHostLeaves off the bot chose %q, want the pass #2777 gives a second free equip", got)
	}
}

// The guard: an equip that left the Greaves unattached while Adeline is
// still on the battlefield (it did not resolve) is still a repeat, so a
// fizzled free equip can't loop.
func TestFreeEquipStaysCappedWhileItsHostRemains(t *testing.T) {
	p := heuristic.New()
	firstGreavesOntoAdeline(t, p)
	again := greavesAfterCombat(t, true, "precombat_main")
	if got := chose(t, again, decide(t, p, again)); got != passMove(0).Label {
		t.Errorf("the bot chose %q: Adeline is still here, so a second free equip is a repeat (#2777)", got)
	}
}
