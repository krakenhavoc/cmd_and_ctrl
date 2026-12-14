package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// pump_timing_test.go pins #6598: a team pump that grants no haste or
// evasion waits for the blocks (Config.HoldTeamPumps).

func pumpsEarly() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.HoldTeamPumps = false
	return heuristic.NewWithConfig(cfg)
}

// pumpPriced is the pump's price and whether the bot takes it, on v.
func pumpPriced(t *testing.T, p *heuristic.Policy, v protocol.GameView, src string) (float64, bool) {
	t.Helper()
	moves := []legal.Move{passMove(0), purphorosPump(t, src)}
	i, _ := decideOn(t, p, v, moves...)
	return rankValue(t, p, input(0, v, moves...), moves[1].Label), i == 1
}

// TestTeamPumpWaitsForTheBlocks: the bot's first main phase, two 3/3s
// able to attack a seat on 20, six mana and nothing to cast. +1/+0 is
// two points more if they attack, and the same two points pumped once
// they have. The bot keeps the mana for the combat; the back-out pumps
// in the main phase, as the issue recorded.
func TestTeamPumpWaitsForTheBlocks(t *testing.T) {
	src := cardID(1)
	board := teamPumpBoard(src,
		creature(cardID(3), 0, "Ogre A", 3, 3),
		creature(cardID(4), 0, "Ogre B", 3, 3))
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withBattlefield(board...), withTurn(5, 0, "precombat_main"))
	if got, took := pumpPriced(t, heuristic.New(), v, src); took || got > 0 {
		t.Errorf("first main phase: the pump is priced %g (taken %v); want it held for the blocks", got, took)
	}
	if got, took := pumpPriced(t, pumpsEarly(), v, src); !took || got <= 0 {
		t.Errorf("back-out: the pump is priced %g (taken %v); want #4320's precombat pump", got, took)
	}

	// Attackers declared, their 3/3 untapped: still before blocks.
	board = teamPumpBoard(src,
		creature(cardID(3), 0, "Ogre A", 3, 3, attacking(1), tapped()),
		creature(cardID(4), 0, "Ogre B", 3, 3, attacking(1), tapped()),
		creature(cardID(9), 1, "Their Ogre", 3, 3))
	v = newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withBattlefield(board...), withTurn(5, 0, "declare_attackers"))
	if got, took := pumpPriced(t, heuristic.New(), v, src); took || got > 0 {
		t.Errorf("declare attackers: the pump is priced %g (taken %v); want it held for the blocks", got, took)
	}
}

// TestTeamPumpPricesTheBlocks: the declare blockers step of the same
// attack. Their 3/3 blocks Ogre A; +1/+0 now kills it and puts a point
// more through with Ogre B, so the bot pumps. With their 3/3 blocking
// and a 5/5 beside it blocking Ogre B, the pump kills nothing and saves
// nothing: no damage goes through either way, and the bot keeps the mana.
func TestTeamPumpPricesTheBlocks(t *testing.T) {
	src := cardID(1)
	board := teamPumpBoard(src,
		creature(cardID(3), 0, "Ogre A", 3, 3, attacking(1), tapped()),
		creature(cardID(4), 0, "Ogre B", 3, 3, attacking(1), tapped()),
		creature(cardID(9), 1, "Their Ogre", 3, 4, blocking(cardID(3))))
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withBattlefield(board...), withTurn(5, 0, "declare_blockers"))
	if got, took := pumpPriced(t, heuristic.New(), v, src); !took || got <= 0 {
		t.Errorf("a block the pump wins: priced %g (taken %v); want the pump", got, took)
	}

	board = teamPumpBoard(src,
		creature(cardID(3), 0, "Ogre A", 3, 3, attacking(1), tapped()),
		creature(cardID(4), 0, "Ogre B", 3, 3, attacking(1), tapped()),
		creature(cardID(9), 1, "Their Wall", 0, 6, blocking(cardID(3))),
		creature(cardID(10), 1, "Their Wurm", 6, 6, blocking(cardID(4))))
	v = newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withBattlefield(board...), withTurn(5, 0, "declare_blockers"))
	if got, took := pumpPriced(t, heuristic.New(), v, src); took || got > 0 {
		t.Errorf("blocks the pump changes nothing in: priced %g (taken %v); want the mana kept", got, took)
	}
}

// TestTeamPumpBeforeAttackersForTheKill: a seat on 5 with no creature and
// my two 2/2s. +1/+0 makes the all-in lethal, which the attack decision
// can only see once the pump is on, so the bot pumps in its first main
// phase.
func TestTeamPumpBeforeAttackersForTheKill(t *testing.T) {
	src := cardID(1)
	board := teamPumpBoard(src,
		creature(cardID(3), 0, "Bear A", 2, 2),
		creature(cardID(4), 0, "Bear B", 2, 2))
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(5))}, withBattlefield(board...), withTurn(5, 0, "precombat_main"))
	if got, took := pumpPriced(t, heuristic.New(), v, src); !took || got <= 0 {
		t.Errorf("the pump that makes the kill: priced %g (taken %v); want it taken", got, took)
	}
}
