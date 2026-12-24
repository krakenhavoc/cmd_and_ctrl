package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mode_team_pump_combined_test.go — #7786: Akroma's Will with both bullets
// (Config.CombineModeTeamPumps) is one team pump, not the mana-value proxy.

func uncombinedModePumps() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.CombineModeTeamPumps = false
	return heuristic.NewWithConfig(cfg)
}

func plainsBoard(n int) []protocol.CardView {
	out := make([]protocol.CardView, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, manaLand(cardID(40+i), 0, "Plains", "Basic Land — Plains", "{W}"))
	}
	return out
}

func willMoves(t *testing.T) []legal.Move {
	return []legal.Move{passMove(0),
		willCast(t, cardID(1), "Cast Akroma's Will (double strike)", 0),
		willCast(t, cardID(1), "Cast Akroma's Will (both)", 0, 1),
		willCast(t, cardID(1), "Cast Akroma's Will (protection)", 1),
	}
}

// df7c76ce turn 8 (boros-voltron): in its own first main phase the bot
// priced both bullets at the proxy, +1.20, in every window, with one,
// two or three creatures. With no creature at all the cast reaches
// nothing and stays in hand; with the switch off it keeps the proxy.
func TestAkromasWillBothBulletsWithNothingToPumpIsNotCast(t *testing.T) {
	commander := creature(cardID(30), 0, "Aurelia", 4, 4)
	commander.IsCommander = true
	commander.Tapped = true
	for name, active := range map[string]int{"own main": 0, "opponent's main": 1} {
		t.Run(name, func(t *testing.T) {
			v := newView([]protocol.PlayerView{newSeat(0, withHand(akromasWill(cardID(1)))), newSeat(1)},
				withBattlefield(append(plainsBoard(6), commander)...), withTurn(9, active, "precombat_main"))
			moves := willMoves(t)
			in := input(0, v, moves...)
			if got := rankValue(t, heuristic.New(), in, moves[2].Label); got > 0 {
				t.Errorf("both bullets with nothing to pump priced %.2f, want at most passing", got)
			}
			if i, why := decideOn(t, heuristic.New(), v, moves...); i != 0 {
				t.Errorf("cast %q with nothing to pump: %s", moves[i].Label, why)
			}
			if got := rankValue(t, uncombinedModePumps(), in, moves[2].Label); got <= 0 {
				t.Errorf("CombineModeTeamPumps off priced both bullets %.2f; the back-out should keep the proxy above passing", got)
			}
		})
	}
}

// Before attackers, both bullets are priced by the board as the single
// bullets are, never below the double-strike bullet they include: flying
// over a ground blocker is worth having before blocks. Creatures that
// can't attack or block this turn get nothing from it.
func TestAkromasWillBothBulletsBeforeCombatIsPricedByTheBoard(t *testing.T) {
	ogre := creature(cardID(60), 1, "Ogre", 4, 4)
	ready := append(plainsBoard(6), creature(cardID(20), 0, "Soldier", 2, 2), creature(cardID(21), 0, "Knight", 3, 3), ogre)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(akromasWill(cardID(1)))), newSeat(1, withLife(40))},
		withBattlefield(ready...), withTurn(9, 0, "precombat_main"))
	moves := willMoves(t)
	in := input(0, v, moves...)
	both, ds := rankValue(t, heuristic.New(), in, moves[2].Label), rankValue(t, heuristic.New(), in, moves[1].Label)
	if both < ds {
		t.Errorf("both bullets %.2f, the double-strike bullet alone %.2f; both does all the one does", both, ds)
	}

	sick := append(plainsBoard(6), creature(cardID(20), 0, "Soldier", 2, 2, tapped()), creature(cardID(21), 0, "Knight", 3, 3, tapped()), ogre)
	v = newView([]protocol.PlayerView{newSeat(0, withHand(akromasWill(cardID(1)))), newSeat(1, withLife(40))},
		withBattlefield(sick...), withTurn(9, 0, "precombat_main"))
	in = input(0, v, moves...)
	if got := rankValue(t, heuristic.New(), in, moves[2].Label); got > 0 {
		t.Errorf("both bullets over tapped creatures priced %.2f, want at most passing", got)
	}
	if off := rankValue(t, uncombinedModePumps(), in, moves[2].Label); off <= 0 {
		t.Errorf("switch off %.2f: the back-out should keep the proxy above passing", off)
	}
}

// After blocks, both bullets are worth what they change: a 3/3 blocked by
// a 4/4 kills it with double strike and lives with indestructible.
func TestAkromasWillBothBulletsAfterBlocksIsPricedByTheBlock(t *testing.T) {
	knight := creature(cardID(21), 0, "Knight", 3, 3, tapped(), attacking(1))
	ogre := creature(cardID(60), 1, "Ogre", 4, 4, blocking(knight.InstanceID))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(akromasWill(cardID(1)))), newSeat(1, withLife(40))},
		withBattlefield(append(plainsBoard(6), knight, ogre)...), withTurn(9, 0, "declare_blockers"))
	moves := willMoves(t)
	in := input(0, v, moves...)
	if got := rankValue(t, heuristic.New(), in, moves[2].Label); got <= 0 {
		t.Errorf("both bullets that win the block priced %.2f, want above passing", got)
	}
	if i, why := decideOn(t, heuristic.New(), v, moves...); i == 0 {
		t.Errorf("passed with the block to win: %s", why)
	}
}

// An opponent's Wrath of God on the stack: indestructible saves the
// bot's creatures, so both bullets are still cast in answer. The proxy
// cast it there; the pump's price alone would not.
func TestAkromasWillBothBulletsAnswerAWrath(t *testing.T) {
	wrath, wi := wrathItem(1, cardID(9))
	mine := []protocol.CardView{creature(cardID(20), 0, "Angel", 4, 4), creature(cardID(21), 0, "Knight", 3, 3)}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(akromasWill(cardID(1)))), newSeat(1)},
		withBattlefield(append(plainsBoard(6), mine...)...),
		withStack(wrath), withStackItems(wi), withTurn(5, 1, "precombat_main"))
	moves := willMoves(t)
	in := input(0, v, moves...)
	if got := rankValue(t, heuristic.New(), in, moves[2].Label); got <= 0 {
		t.Errorf("both bullets against a Wrath priced %.2f, want above passing: indestructible saves two creatures", got)
	}
}

func TestCombineModeTeamPumpsIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().CombineModeTeamPumps {
		t.Error("DefaultConfig does not combine a cast's team pump modes")
	}
	if heuristic.BaselineConfig().CombineModeTeamPumps {
		t.Error("BaselineConfig combines a cast's team pump modes; want it off")
	}
}
