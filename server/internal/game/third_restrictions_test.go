package game

import (
	"encoding/json"
	"strings"
	"testing"
)

// S82 #5458: the third restriction set (Angel of Jubilation's world rule,
// CR 101.2, CR 118.3) is additive on disk. A characteristic carrying the
// bit round-trips through JSON, one without it writes no field (so a
// snapshot from before the set existed reads back unchanged), and the
// layer-dependency comparison sees it.
func TestThirdRestrictionsRoundTripAndAreOmittedWhenEmpty(t *testing.T) {
	in := Characteristic{ThirdRestrictions: PlayersCantPayLifeOrSacrificeCreaturesToCastOrActivate}
	raw, err := json.Marshal(in)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var out Characteristic
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !out.ThirdRestrictions.Has(PlayersCantPayLifeOrSacrificeCreaturesToCastOrActivate) {
		t.Errorf("the bit was lost on a round trip: %s", raw)
	}
	empty, err := json.Marshal(Characteristic{})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if strings.Contains(string(empty), "ThirdRestrictions") {
		t.Errorf("an empty set is written: %s", empty)
	}
	if sameCharacteristic(in, Characteristic{}) {
		t.Error("the layer-dependency comparison does not see the third set")
	}
}
