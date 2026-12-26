package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// extra_combat_each_test.go is Config.PriceEachCombatUntaps (#8300): Full
// Throttle's two added combats, each untapping the creatures that attacked
// this turn, priced by the attacks they add.

func noEachCombatUntaps() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceEachCombatUntaps = false
	return heuristic.NewWithConfig(cfg)
}

// eachCombatTable is extraCombatTable with Full Throttle's declaration:
// two added combats, `each_combat`.
func eachCombatTable(t *testing.T, step string, oppLife int, attacked bool) (protocol.GameView, []legal.Move) {
	t.Helper()
	v, moves := extraCombatTable(t, step, oppLife, attacked, "each_combat")
	v.Seats[0].Hand.Cards[0].Purpose.ExtraCombat = 2
	return v, moves
}

// Before combat the three 4/4s swing in both added combats and again in
// the turn's own, untapped at each: 36 at a seat on 30. Full Throttle is
// cast over the 4/4; with the switch off it is the floor and loses.
func TestEachCombatUntapsIsCastForTheKillBeforeCombat(t *testing.T) {
	v, moves := eachCombatTable(t, "precombat_main", 30, false)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 {
		t.Errorf("decided %d (%s); three swings of 12 kill, so Full Throttle goes", i, why)
	}
	if i, _ := decideOn(t, noEachCombatUntaps(), v, moves...); i == 1 {
		t.Errorf("with the switch off Full Throttle was cast too; the test no longer shows the difference")
	}
}

// After the three 4/4s attacked, the added combats untap them twice: 24
// more at a seat on 24.
func TestEachCombatUntapsIsCastForTheKillAfterCombat(t *testing.T) {
	v, moves := eachCombatTable(t, "postcombat_main", 24, true)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 {
		t.Errorf("decided %d (%s); the untapped attackers swing twice for the kill, so Full Throttle goes", i, why)
	}
	if i, _ := decideOn(t, noEachCombatUntaps(), v, moves...); i == 1 {
		t.Errorf("with the switch off Full Throttle was cast too; the test no longer shows the difference")
	}
	// Tapped but not attackers (tapped for mana, say): the trigger
	// untaps nobody, and the spell adds no attack.
	v, moves = eachCombatTable(t, "postcombat_main", 24, true)
	v.Log = nil
	if i, why := decideOn(t, heuristic.New(), v, moves...); i == 1 {
		t.Errorf("decided %d (%s); nothing attacked and everything is tapped, so it untaps nobody", i, why)
	}
}

func TestPriceEachCombatUntapsIsOnByDefault(t *testing.T) {
	if !heuristic.DefaultConfig().PriceEachCombatUntaps || heuristic.BaselineConfig().PriceEachCombatUntaps {
		t.Fatal("PriceEachCombatUntaps wants on in DefaultConfig and off in BaselineConfig")
	}
}
