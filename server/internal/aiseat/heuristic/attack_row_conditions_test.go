package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_row_conditions_test.go pins #7638's two switches:
// Config.AttackRowConditions (Bitter Work) and
// Config.AttackCountedDamage (Giggling Skitterspike).

// attackRowBoard is atk facing one opponent on 40 whose untapped 1/7
// stops it without killing it, with extra beside atk and lib cards in the
// bot's library.
func attackRowBoard(t *testing.T, lib int, atk protocol.CardView, extra ...protocol.CardView) aiseat.Input {
	t.Helper()
	cards := append([]protocol.CardView{atk, creature(cardID(901), 1, "Wall", 1, 7)}, extra...)
	v := newView([]protocol.PlayerView{newSeat(0, withLibraryCount(lib)), newSeat(1)},
		withBattlefield(cards...), withTurn(9, 0, "declare_attackers"))
	return input(0, v, passMove(0), attackMove(t, 0, atk.InstanceID, 1))
}

func bitterWork() protocol.CardView {
	c := permanentCard(cardID(50), "Bitter Work", "Enchantment")
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Bitter Work — draw a card",
		Purpose: &protocol.PurposeView{Fires: "you_attack_player", AttackerMinPower: 4, Draws: 1}}}
	return c
}

func TestBitterWorkPaysForAnAttack(t *testing.T) {
	in := attackRowBoard(t, 60, creature(cardID(1), 0, "Grumgully", 4, 4), bitterWork())
	d := decideWith(t, in, nil)
	if !attacked(t, in, d) || !strings.Contains(d.Reason, "attack triggers") {
		t.Errorf("chose %q (%s), want the attack for Bitter Work's card", chose(t, in, d), d.Reason)
	}
	d = decideWith(t, in, func(c *heuristic.Config) { c.AttackRowConditions = false })
	if attacked(t, in, d) {
		t.Errorf("switch off: chose %q (%s), want the pass", chose(t, in, d), d.Reason)
	}
}

// A creature under the power floor draws nothing, and a card the library
// doesn't hold is no reason to attack.
func TestBitterWorkPaysNothing(t *testing.T) {
	for name, in := range map[string]aiseat.Input{
		"a 3-power attacker": attackRowBoard(t, 60, creature(cardID(1), 0, "Bear", 3, 4), bitterWork()),
		"an empty library":   attackRowBoard(t, 0, creature(cardID(1), 0, "Grumgully", 4, 4), bitterWork()),
	} {
		if d := decideWith(t, in, nil); attacked(t, in, d) {
			t.Errorf("%s: chose %q (%s), want the pass", name, chose(t, in, d), d.Reason)
		}
	}
}

func skitterspike(power int) protocol.CardView {
	c := creature(cardID(1), 0, "Giggling Skitterspike", power, 1, keywords("indestructible"))
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Damage equal to its power to each opponent",
		Purpose: &protocol.PurposeView{Fires: "self_attacks", DamageEachOpponentPower: true}}}
	return c
}

func TestSkitterspikeAttacksForItsPing(t *testing.T) {
	in := attackRowBoard(t, 60, skitterspike(1))
	d := decideWith(t, in, nil)
	if !attacked(t, in, d) || !strings.Contains(d.Reason, "attack triggers") {
		t.Errorf("chose %q (%s), want the attack for the ping", chose(t, in, d), d.Reason)
	}
	d = decideWith(t, in, func(c *heuristic.Config) { c.AttackCountedDamage = false })
	if attacked(t, in, d) {
		t.Errorf("switch off: chose %q (%s), want the pass", chose(t, in, d), d.Reason)
	}
	// At 0 power it deals nothing.
	in = attackRowBoard(t, 60, skitterspike(0))
	if d := decideWith(t, in, nil); attacked(t, in, d) {
		t.Errorf("at 0 power: chose %q (%s), want the pass", chose(t, in, d), d.Reason)
	}
}

func TestAttackRowDefaults(t *testing.T) {
	if c := heuristic.DefaultConfig(); !c.AttackRowConditions || !c.AttackCountedDamage {
		t.Error("DefaultConfig has a #7638 switch off")
	}
	if c := heuristic.BaselineConfig(); c.AttackRowConditions || c.AttackCountedDamage {
		t.Error("BaselineConfig has a #7638 switch on")
	}
}
