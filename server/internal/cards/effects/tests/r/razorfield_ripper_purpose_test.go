package testsr

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestRazorfieldRipperDeclaresItsAttackPump (#10293): the attack trigger
// says it gives the attacker +X/+X, X its controller's energy after its own
// {E} (heuristic/host_attack_pump.go reads it).
func TestRazorfieldRipperDeclaresItsAttackPump(t *testing.T) {
	s, ok := effects.Lookup("ef842299-8a31-4793-9142-2bcd7a8b2fab")
	if !ok || s.Name != "Razorfield Ripper" || len(s.Triggered) != 1 {
		t.Fatalf("Razorfield Ripper is not in the catalog with one triggered row")
	}
	p := s.Triggered[0].Purpose
	if p.Fires != game.FiresHostAttacks || p.Energy != 1 || p.AttackerPump == nil || p.AttackerPump.Power != 0 || p.AttackerPump.Toughness != 0 || len(p.AttackerPump.Keywords) > 0 || !p.AttackerPumpPerEnergy {
		t.Errorf("Razorfield Ripper's row declares %+v (pump %+v), want host_attacks, Energy 1, AttackerPump {} per energy", p, p.AttackerPump)
	}
}

// TestAttackerPumpIsAHostAttacksRowOnly (#10293).
func TestAttackerPumpIsAHostAttacksRowOnly(t *testing.T) {
	refused := func(slot effects.PurposeSlot, p game.Purpose) (bad bool) {
		defer func() { bad = recover() != nil }()
		effects.CheckPurpose("Test Card", "ability 0", slot, p)
		return false
	}
	pump := &game.Pump{Power: 2, Toughness: 2}
	if refused(effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresHostAttacks, AttackerPump: pump}) {
		t.Error("a host_attacks pump was refused")
	}
	for name, c := range map[string]struct {
		slot effects.PurposeSlot
		p    game.Purpose
	}{
		"self_attacks":       {effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresSelfAttacks, AttackerPump: pump}},
		"activated":          {effects.PurposeOnActivated, game.Purpose{AttackerPump: pump}},
		"a shrink":           {effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresHostAttacks, AttackerPump: &game.Pump{Power: -1}}},
		"energy without one": {effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresHostAttacks, AttackerPumpPerEnergy: true}},
	} {
		if !refused(c.slot, c.p) {
			t.Errorf("%s: an AttackerPump there was accepted", name)
		}
	}
}
