package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// life_gain_lock_test.go pins #7708's Config.LifeGainReadsLock
// (life_gain_lock.go): a life-gain payoff never fires while the bot
// can't gain life.

// levelUnderLock is class_level_test.go's Raccoon board, with the bot's
// seat able or unable to gain life.
func levelUnderLock(t *testing.T, locked bool) (aiseat.Input, string) {
	t.Helper()
	src := cardID(1)
	board := append(manaLands(3, 0, 90), gourmandsTalent(src), lifelinker(cardID(3), 0, "Lifelink Cat", 2, 2))
	me := newSeat(0)
	me.CantGainLife = locked
	v := newView([]protocol.PlayerView{me, newSeat(1)}, withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), levelUpMove(t, src)}
	return input(0, v, moves...), moves[1].Label
}

// TestGourmandsLevelTwoWaitsUnderTheLordOfPain: judged51's
// judged-2beb727f-1545-s2 in small. The bot can't gain life (The Lord of
// Pain), so level 2's Raccoons never come: the level is priced below
// the flat ActivateBase (0.50) a Clue's draw has, though over passing.
// With the switch off the lifelinker's expected gains price it as if
// they could happen.
func TestGourmandsLevelTwoWaitsUnderTheLordOfPain(t *testing.T) {
	in, label := levelUnderLock(t, true)
	on := rankValue(t, heuristic.New(), in, label)
	cfg := heuristic.DefaultConfig()
	cfg.LifeGainReadsLock = false
	off := rankValue(t, heuristic.NewWithConfig(cfg), in, label)
	base := heuristic.DefaultConfig().ActivateBase
	if on >= base || on <= 0 {
		t.Errorf("level 2 under the lock priced %.2f; want below the flat %.2f and over passing", on, base)
	}
	if off <= base+0.5 {
		t.Errorf("with the switch off level 2 priced %.2f; want the Raccoons priced as before (well over %.2f)", off, base)
	}
}

// TestGourmandsLevelTwoStillPricedWhenTheBotCanGainLife is the guard: the
// same board with no lock is priced the same with the switch on or off.
func TestGourmandsLevelTwoStillPricedWhenTheBotCanGainLife(t *testing.T) {
	in, label := levelUnderLock(t, false)
	on := rankValue(t, heuristic.New(), in, label)
	cfg := heuristic.DefaultConfig()
	cfg.LifeGainReadsLock = false
	off := rankValue(t, heuristic.NewWithConfig(cfg), in, label)
	if on != off {
		t.Errorf("level 2 priced %.2f on, %.2f off with no lock; want no change", on, off)
	}
	if d := decide(t, heuristic.New(), in); d.Index != 1 {
		t.Errorf("chose %q (%s), want the level-up", chose(t, in, d), d.Reason)
	}
}
