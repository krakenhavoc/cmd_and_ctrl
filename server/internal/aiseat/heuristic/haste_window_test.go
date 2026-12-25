package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// haste_window_test.go is #7150's Config.HasteNeedsOpenAttack
// (haste_window.go), on judged-877466f0-1575-s0's card made big enough for
// the haste to clear the instant-speed bar.
func TestHasteOnceAnAttackerIsDeclared(t *testing.T) {
	fresh := ceratops()
	fresh.Power, fresh.Toughness, fresh.SummoningSick = 12, 12, true
	attacker := creature(cardID(2), 0, "Pantlaza", 5, 3)
	attacker.AttackingTarget = seatID(1).String()
	attacker.Tapped = true
	home := creature(cardID(2), 0, "Pantlaza", 5, 3)
	home.Tapped = true
	late := withConfig(func(c *heuristic.Config) { c.HasteNeedsOpenAttack = false })

	declared := ceratopsRowInput(t, 0, "declare_attackers", fresh, attacker)
	if got := chose(t, declared, decide(t, heuristic.New(), declared)); got != "Pass priority" {
		t.Errorf("with an attacker declared the bot chose %q; the haste is too late", got)
	}
	if got := chose(t, declared, decide(t, late, declared)); got == "Pass priority" {
		t.Error("with the switch off it passed too; the test shows nothing")
	}
	// The guards: haste is bought while the creature can still attack.
	for name, in := range map[string][]protocol.CardView{
		"declare_attackers": {fresh, home},
		"begin_combat":      {fresh, home},
		"precombat_main":    {fresh, home},
	} {
		window := ceratopsRowInput(t, 0, name, in...)
		if got := chose(t, window, decide(t, heuristic.New(), window)); got == "Pass priority" {
			t.Errorf("%s, nothing declared: the bot passed on a 12/12's haste", name)
		}
	}
}

// The switch is on by default and off in the frozen baseline.
func TestHasteNeedsOpenAttackSwitch(t *testing.T) {
	if !heuristic.DefaultConfig().HasteNeedsOpenAttack || heuristic.BaselineConfig().HasteNeedsOpenAttack {
		t.Error("HasteNeedsOpenAttack must be on in DefaultConfig and off in BaselineConfig")
	}
}
