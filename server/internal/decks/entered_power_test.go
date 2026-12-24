package decks

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// TestEnteredPowerTriggersDeclareTheirDamage pins the triggers that deal
// damage equal to the entering creature's power (#6719), which the bot
// otherwise prices as removing whatever they target.
func TestEnteredPowerTriggersDeclareTheirDamage(t *testing.T) {
	for name, oracle := range map[string]string{
		"Pyrogoyf":                  "7fd7457a-388d-4cca-a7cf-86b4ea922037",
		"Warstorm Surge":            "42fb1a1c-ab3d-4cdc-a6ff-a591f7481583",
		"Be'lakor, the Dark Master": "3690ca72-c925-42ab-acc2-7cc1fda05789",
		"Murderous Redcap Avatar":   "7e93a3f3-ee5e-4ff0-bd52-90639d8e2811",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s: not registered", name)
			continue
		}
		declared := false
		for _, tr := range spec.Triggered {
			for _, e := range tr.Purpose.Targets.List() {
				declared = declared || e.DamageIsEnteredPower
			}
		}
		if !declared {
			t.Errorf("%s: no trigger declares DamageIsEnteredPower", name)
		}
	}
}
