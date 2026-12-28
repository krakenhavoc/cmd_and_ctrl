package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// evasion_grant_wait_test.go is #9784's Config.EvasionGrantsWaitForCombat
// (evasion_grant_wait.go): Rogue's Passage waits from the precombat main
// for the beginning of combat, and is made there at the main phase's bar
// although its price is below InstantThreshold. The logged window (seed
// 28206 turn 10) is a strength position (suite/issue9784_9785_test.go).
func TestEvasionGrantWaitsForTheBeginningOfCombat(t *testing.T) {
	src, mine := cardID(1), cardID(3)
	at := func(step string) protocol.GameView {
		return newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
			withBattlefield(append(twoPlains(), rogueGranter(src), creature(mine, 0, "Bear", 3, 3),
				creature(cardID(2), 1, "Their Wall", 4, 4))...), withTurn(3, 0, step))
	}
	moves := []legal.Move{passMove(0), grantMove(t, src, mine)}
	off := withConfig(func(c *heuristic.Config) { c.EvasionGrantsWaitForCombat = false })
	if i, why := decideOn(t, off, at("precombat_main"), moves...); i != 1 {
		t.Fatalf("switch off, main phase: picked %d (%s); want the grant, or the test shows nothing", i, why)
	}
	if i, why := decideOn(t, heuristic.New(), at("precombat_main"), moves...); i != 0 {
		t.Errorf("main phase: picked %d (%s); want the grant held for the combat", i, why)
	}
	if i, why := decideOn(t, heuristic.New(), at("begin_combat"), moves...); i != 1 {
		t.Errorf("beginning of combat: picked %d (%s); want the grant", i, why)
	}
	if i, _ := decideOn(t, off, at("begin_combat"), moves...); i != 0 {
		t.Errorf("switch off, beginning of combat: the grant cleared InstantThreshold; the test no longer shows the bar")
	}
	// An opponent's beginning of combat is no such window.
	theirs := at("begin_combat")
	theirs.Turn.ActiveSeat = 1
	if i, why := decideOn(t, heuristic.New(), theirs, moves...); i != 0 {
		t.Errorf("an opponent's beginning of combat: picked %d (%s); want the pass", i, why)
	}
}
