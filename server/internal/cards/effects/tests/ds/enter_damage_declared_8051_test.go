package testsds

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// enter_damage_declared_8051_test.go — #8051 (data79): a permanent whose
// "When this enters" (or "enters or attacks") trigger deals damage to one
// target creature an opponent controls declares the damage, so the bot
// prices the cast by the kill it makes.
func TestEnterDamageToAnOpposingCreatureIsDeclared8051(t *testing.T) {
	for _, c := range []struct {
		name, oracle string
		damage       int
	}{
		{"Skysovereign, Consul Flagship", "50b14338-9318-4327-a1dd-c0ef38903cc4", 3},
		{"Annie Joins Up", "4c3ad545-b375-44a7-a24e-58baacc4e4b6", 5},
		{"Nova Hellkite", "9635d79e-62ec-4d80-ae37-2793489cc13b", 1},
		{"Lava-Field Overlord", "f19a8c7e-1552-4786-a403-dd51c5cb2a7d", 4},
	} {
		spec, ok := effects.Lookup(c.oracle)
		if !ok {
			t.Fatalf("%s is not registered", c.name)
		}
		if spec.Purpose.EntersDamagesCreature != c.damage {
			t.Errorf("%s declares %+v, want EntersDamagesCreature %d", c.name, spec.Purpose, c.damage)
		}
	}
}
