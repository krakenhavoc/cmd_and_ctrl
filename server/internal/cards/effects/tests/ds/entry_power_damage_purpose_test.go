package testsds

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestEntryPowerDamageAndCopiesDeclared pins #7381's two facts on the cards
// that declare them.
func TestEntryPowerDamageAndCopiesDeclared(t *testing.T) {
	for _, c := range []struct {
		oracle, name string
		damage       *game.EntryPowerDamage
		copies       *game.CopiesCreature
	}{
		{"7fd7457a-388d-4cca-a7cf-86b4ea922037", "Pyrogoyf", &game.EntryPowerDamage{Subtype: "lhurgoyf"}, nil},
		{"f8e17f4f-080d-4bba-bd05-ca27e94ccecc", "Terror of the Peaks", &game.EntryPowerDamage{Others: true}, nil},
		{"42fb1a1c-ab3d-4cdc-a6ff-a591f7481583", "Warstorm Surge", &game.EntryPowerDamage{}, nil},
		{"ce8af7dd-49df-4419-9776-4157efc60b0f", "Satya, Aetherflux Genius", nil, &game.CopiesCreature{Nontoken: true}},
		{"17e45fd8-c924-4b42-87ad-189469a8dd18", "Loki, the Deceiver", nil, &game.CopiesCreature{Subtype: "villain"}},
	} {
		spec, ok := effects.Lookup(c.oracle)
		if !ok {
			t.Errorf("%s is not registered", c.name)
			continue
		}
		var damage *game.EntryPowerDamage
		var copies *game.CopiesCreature
		for _, tr := range spec.Triggered {
			if tr.Purpose.EntryPowerDamage != nil {
				damage = tr.Purpose.EntryPowerDamage
			}
			if tr.Purpose.CopiesCreature != nil {
				copies = tr.Purpose.CopiesCreature
			}
		}
		if (damage == nil) != (c.damage == nil) || damage != nil && *damage != *c.damage {
			t.Errorf("%s declares entry damage %+v, want %+v", c.name, damage, c.damage)
		}
		if (copies == nil) != (c.copies == nil) || copies != nil && *copies != *c.copies {
			t.Errorf("%s declares copies %+v, want %+v", c.name, copies, c.copies)
		}
	}
}
