package heuristic

import "testing"

// TestLaurineIsNotFedAWantedRock pins two judged windows of #7872's
// Config.WantedRockCostsMana: Laurine, the Diversion's goad took Mind
// Stone with Black Market Connections in hand, and Sol Ring on round 2.
func TestLaurineIsNotFedAWantedRock(t *testing.T) {
	const goad = "Laurine, the Diversion: {2}, Sacrifice an artifact or creature: Goad target creature. "
	// #7893's PriceGoadRows passes on both boards by itself, so it is off here
	// to show what this switch does alone.
	alone := DefaultConfig()
	alone.PriceGoadRows = false
	off := alone
	off.WantedRockCostsMana = false
	for id, old := range map[string]string{
		"judged-ce272312-546-s3": goad + "(sacrificing Mind Stone) targeting Kaust, Eyes of the Glade",
		"judged-7bd6bdf4-748-s0": goad + "(sacrificing Sol Ring) targeting Zinnia, Valley's Voice",
	} {
		in := loadStrengthPosition(t, id)
		for _, cfg := range []Config{DefaultConfig(), alone} {
			if got := spareRockChose(t, in, cfg); got != "Pass priority" {
				t.Errorf("%s: chose %q, want the pass", id, got)
			}
		}
		if got := spareRockChose(t, in, off); got != old {
			t.Errorf("%s, switch off: chose %q, want the old %q", id, got, old)
		}
	}
}
