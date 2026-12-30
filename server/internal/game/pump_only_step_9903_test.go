package game

import "testing"

// A pump sized by its source's power reads that power (Jyoti, Moag
// Ancient, #9903), so it is no pump-only step: another pump of the source
// changes what it adds, and the two don't commute (pumpsCommuteOn).
func TestPumpOnlyStepRefusesASourcePowerAmount(t *testing.T) {
	if !pumpOnlyStep(FootprintStep{Kind: FootprintPumpEachCreature, N: 1}) {
		t.Error("a +1/+1 team pump is not pump-only")
	}
	jyoti := FootprintStep{Kind: FootprintPumpEachCreature, LandCreatures: true, AmountFromSourcePower: true}
	if pumpOnlyStep(jyoti) {
		t.Error("a pump sized by its source's power is pump-only")
	}
	a := &triggerAccess{steps: []FootprintStep{jyoti}}
	if pumpOnlyAccess(a) {
		t.Error("Jyoti's item is pump-only")
	}
}
