package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_deck_out_test.go is Config.AttackDrawsCheckLibrary (#7563,
// judged49): no attacker whose own attack trigger draws the bot out.

func attackDecksOut() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.AttackDrawsCheckLibrary = false
	return heuristic.NewWithConfig(c)
}

// stormshellSwing is judged49's window in small: the bot's Ambling
// Stormshell (three draws when it attacks) and a Bear against an
// opponent on 10 with no creature, the bot's library at lib cards.
func stormshellSwing(t *testing.T, lib int) aiseat.Input {
	t.Helper()
	shell := creature(cardID(1), 0, "Ambling Stormshell", 5, 9)
	shell.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Put three stun counters on it and draw three cards",
		Purpose: &protocol.PurposeView{Fires: "self_attacks", Draws: 3}}}
	bear := creature(cardID(2), 0, "Grizzly Bears", 2, 2)
	view := newView([]protocol.PlayerView{newSeat(0, withLife(16), withLibraryCount(lib)), newSeat(1, withLife(10))},
		withBattlefield(shell, bear), withTurn(19, 0, "declare_attackers"))
	return input(0, view, passMove(0), attackMove(t, 0, shell.InstanceID, 1), attackMove(t, 0, bear.InstanceID, 1))
}

func TestStormshellStaysHomeOnATwoCardLibrary(t *testing.T) {
	in := stormshellSwing(t, 2)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "Attack Seat1 with "+cardID(1) {
		t.Errorf("the heuristic chose %q: three draws from a library of two lose the game", got)
	}
	if got := chose(t, in, decide(t, attackDecksOut(), in)); got != "Attack Seat1 with "+cardID(1) {
		t.Errorf("with AttackDrawsCheckLibrary off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

func TestStormshellAttacksWithALibraryToDrawFrom(t *testing.T) {
	in := stormshellSwing(t, 10)
	a := chose(t, in, decide(t, heuristic.New(), in))
	b := chose(t, in, decide(t, attackDecksOut(), in))
	if a != b {
		t.Errorf("a ten-card library changed the pick: %q, off %q", a, b)
	}
}

func TestAttackDrawsCheckLibraryDefaults(t *testing.T) {
	if !heuristic.DefaultConfig().AttackDrawsCheckLibrary {
		t.Error("DefaultConfig has AttackDrawsCheckLibrary off")
	}
	if heuristic.BaselineConfig().AttackDrawsCheckLibrary {
		t.Error("BaselineConfig has AttackDrawsCheckLibrary on")
	}
}
