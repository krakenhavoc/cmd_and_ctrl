package protocol

import (
	"reflect"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #8543: every term of a declared return reaches the wire, and a plain
// return says nothing about terms.
func TestReturnTermsReachTheWire(t *testing.T) {
	terms := game.ReturnTerms{Cards: 2, SacrificesCreature: true, Tapped: true, SacrificedAtEndStep: true,
		OffMainBlight: 3, MaxManaValue: 4, KickedGainsLife: true, SpentColor: "B"}
	if v := reflect.ValueOf(terms); true {
		for i := range v.NumField() {
			if v.Field(i).IsZero() {
				t.Fatalf("the test leaves %s zero", v.Type().Field(i).Name)
			}
		}
	}
	entries := []game.TargetPurpose{{Slot: 0, Reanimates: true, ReturnTerms: &terms}, {Slot: 1, Reanimates: true}}
	got := viewOfPurpose(game.Purpose{Targets: game.ForTargets(entries...)})
	if got == nil || got.Targets == nil || len(*got.Targets) != 2 {
		t.Fatalf("view %+v, want two entries", got)
	}
	want := &ReturnTermsView{Cards: 2, SacrificesCreature: true, Tapped: true, SacrificedAtEndStep: true,
		OffMainBlight: 3, MaxManaValue: 4, KickedGainsLife: true, SpentColor: "B"}
	if rt := (*got.Targets)[0].ReturnTerms; !reflect.DeepEqual(rt, want) {
		t.Errorf("terms %+v, want %+v", rt, want)
	}
	if rt := (*got.Targets)[1].ReturnTerms; rt != nil {
		t.Errorf("a plain return carries terms %+v", rt)
	}
}
