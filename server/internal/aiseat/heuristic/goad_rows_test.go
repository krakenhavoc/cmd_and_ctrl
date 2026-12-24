package heuristic

import "testing"

// #7872's WantedRockCostsMana keeps the rock on both boards by itself, so it is
// off here to show what this switch does alone.
func onlyGoadRows(c *Config) { c.WantedRockCostsMana = false }

func noGoadRows(c *Config) { c.PriceGoadRows, c.WantedRockCostsMana = false, false }

// Laurine's goads paid with Mind Stone, at a 2/2 the bot's creatures hold,
// and with Sol Ring.
func TestAGoadIsWorthTheAttackItTurnsAway(t *testing.T) {
	for _, tc := range []struct{ id, on, off string }{
		{"judged-ce272312-546-s3", "Pass priority", "Laurine, the Diversion: {2}, Sacrifice an artifact or creature: Goad target creature. (sacrificing Mind Stone) targeting Kaust, Eyes of the Glade"},
		// #7253's third window: her goad at Junk Winder is still on the stack,
		// so GoadSkipsGoaded says nothing of a second one, at Zinnia, for Sol
		// Ring and both lands in the upkeep.
		{"judged-7bd6bdf4-748-s0", "Pass priority", "Laurine, the Diversion: {2}, Sacrifice an artifact or creature: Goad target creature. (sacrificing Sol Ring) targeting Zinnia, Valley's Voice"},
	} {
		in := loadStrengthPosition(t, tc.id)
		for _, cfg := range []Config{DefaultConfig(), switchedOff(onlyGoadRows)} {
			if got := decidedLabel(t, cfg, in); got != tc.on {
				t.Errorf("%s: chose %q, want %q", tc.id, got, tc.on)
			}
		}
		if got := decidedLabel(t, switchedOff(noGoadRows), in); got != tc.off {
			t.Errorf("%s: with PriceGoadRows off chose %q, want %q as played", tc.id, got, tc.off)
		}
	}
	// Guard: Kaust as an 8/8 none of the bot's creatures holds is an attack
	// worth Mind Stone to turn away.
	in := loadStrengthPosition(t, "judged-ce272312-546-s3")
	kaust := permanentNamed(t, &in, "Kaust, Eyes of the Glade")
	kaust.Power, kaust.Toughness = 8, 8
	const want = "Laurine, the Diversion: {2}, Sacrifice an artifact or creature: Goad target creature. (sacrificing Mind Stone) targeting Kaust, Eyes of the Glade"
	if got := decidedLabel(t, DefaultConfig(), in); got != want {
		t.Errorf("chose %q, want the goad at an 8/8", got)
	}
}
