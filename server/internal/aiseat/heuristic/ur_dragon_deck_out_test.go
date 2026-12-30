package heuristic_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ur_dragon_deck_out_test.go is Config.AttackDrawsCountTeamRows (#10265):
// The Ur-Dragon's "whenever one or more Dragons you control attack, draw
// that many cards" counts against the bot's library as it declares.

func teamRowsOff() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.AttackDrawsCountTeamRows = false
	return heuristic.NewWithConfig(c)
}

// urDragonSwing is seed 17911306's turn 12 in small: the bot at 10 life
// with a library of 6, The Ur-Dragon and 11 more Dragons able to attack,
// against an opponent on 30 with no creature. declared Dragons have been
// declared already.
func urDragonSwing(t *testing.T, declared int) aiseat.Input {
	t.Helper()
	ur := creature(cardID(1), 0, "The Ur-Dragon", 10, 10)
	ur.TypeLine = "Legendary Creature — Dragon Avatar"
	ur.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered",
		Label:   "The Ur-Dragon — draw that many cards, then you may put a permanent card from your hand onto the battlefield",
		Purpose: &protocol.PurposeView{Fires: "creature_attacks", FiresSubtype: "Dragon", Draws: 1}}}
	cards := []protocol.CardView{ur}
	for i := 2; i <= 12; i++ {
		d := creature(cardID(i), 0, fmt.Sprintf("Dragon %d", i), 4, 4)
		d.TypeLine = "Creature — Dragon"
		cards = append(cards, d)
	}
	moves := []legal.Move{passMove(0)}
	for i := range cards {
		if i < declared {
			cards[i].AttackingTarget = seatID(1).String()
			continue
		}
		moves = append(moves, attackMove(t, 0, cards[i].InstanceID, 1))
	}
	view := newView([]protocol.PlayerView{newSeat(0, withLife(10), withLibraryCount(6)), newSeat(1, withLife(30))},
		withBattlefield(cards...), withTurn(12, 0, "declare_attackers"))
	return input(0, view, moves...)
}

func TestUrDragonKeepsTheSeventhDragonHomeOnALibraryOfSix(t *testing.T) {
	in := urDragonSwing(t, 6)
	if got := chose(t, in, decide(t, heuristic.New(), in)); strings.HasPrefix(got, "Attack") {
		t.Errorf("the heuristic chose %q: a seventh attacking Dragon draws 7 from a library of 6", got)
	}
	if got := chose(t, in, decide(t, teamRowsOff(), in)); !strings.HasPrefix(got, "Attack") {
		t.Errorf("with AttackDrawsCountTeamRows off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// A sixth Dragon draws the last card: the next draw step loses.
func TestUrDragonLeavesACardInTheLibrary(t *testing.T) {
	in := urDragonSwing(t, 5)
	if got := chose(t, in, decide(t, heuristic.New(), in)); strings.HasPrefix(got, "Attack") {
		t.Errorf("the heuristic chose %q: a sixth attacking Dragon draws the last card of 6", got)
	}
}

func TestUrDragonStillAttacksWhileTheLibraryCovers(t *testing.T) {
	in := urDragonSwing(t, 3)
	if got := chose(t, in, decide(t, heuristic.New(), in)); !strings.HasPrefix(got, "Attack") {
		t.Errorf("the heuristic chose %q: a fourth Dragon draws 4 of 6", got)
	}
}

func TestAttackDrawsCountTeamRowsDefaults(t *testing.T) {
	if !heuristic.DefaultConfig().AttackDrawsCountTeamRows {
		t.Error("DefaultConfig has AttackDrawsCountTeamRows off")
	}
	if heuristic.BaselineConfig().AttackDrawsCountTeamRows {
		t.Error("BaselineConfig has AttackDrawsCountTeamRows on")
	}
}
