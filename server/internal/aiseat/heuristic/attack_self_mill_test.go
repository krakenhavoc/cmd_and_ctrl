package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_self_mill_test.go is Config.AttackMillsKeepLibrary (#8654,
// data123 seed 12270302 round 14): no attacker whose own attack trigger
// mills the library under the floor for no kill.

func attackMillsOut() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.AttackMillsKeepLibrary = false
	return heuristic.NewWithConfig(c)
}

// winterSwing is the window in small: the bot's Winter, Cynical
// Opportunist (2/2 deathtouch, mill three when she attacks) against an
// opponent on the given life with no creature, the bot at 39 and its
// library at lib cards.
func winterSwing(t *testing.T, lib, oppLife int) aiseat.Input {
	t.Helper()
	winter := creature(cardID(1), 0, "Winter, Cynical Opportunist", 2, 2, keywords("deathtouch"))
	winter.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Winter, Cynical Opportunist — mill three cards",
		Purpose: &protocol.PurposeView{Fires: "self_attacks", SelfMills: 3}}}
	view := newView([]protocol.PlayerView{newSeat(0, withLife(39), withLibraryCount(lib)), newSeat(1, withLife(oppLife))},
		withBattlefield(winter), withTurn(47, 0, "declare_attackers"))
	return input(0, view, passMove(0), attackMove(t, 0, winter.InstanceID, 1))
}

func TestWinterStaysHomeOnAThreeCardLibrary(t *testing.T) {
	in := winterSwing(t, 3, 10)
	attack := "Attack Seat1 with " + cardID(1)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == attack {
		t.Errorf("the heuristic chose %q: milling three from a library of three for 2 damage loses to the next draw", got)
	}
	if got := chose(t, in, decide(t, attackMillsOut(), in)); got != attack {
		t.Errorf("with AttackMillsKeepLibrary off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

func TestWinterAttacksWithAFullLibrary(t *testing.T) {
	in := winterSwing(t, 40, 10)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Attack Seat1 with "+cardID(1) {
		t.Errorf("at a library of 40 the heuristic chose %q, not the attack", got)
	}
}

func TestWinterAttacksForTheKill(t *testing.T) {
	in := winterSwing(t, 3, 2)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Attack Seat1 with "+cardID(1) {
		t.Errorf("with the opponent on 2 the heuristic chose %q, not the lethal attack", got)
	}
}

func TestAttackMillsKeepLibraryDefaults(t *testing.T) {
	if !heuristic.DefaultConfig().AttackMillsKeepLibrary {
		t.Error("DefaultConfig has AttackMillsKeepLibrary off")
	}
	if heuristic.BaselineConfig().AttackMillsKeepLibrary {
		t.Error("BaselineConfig has AttackMillsKeepLibrary on")
	}
}
