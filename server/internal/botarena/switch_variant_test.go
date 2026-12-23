package botarena

import (
	"reflect"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// #7514: any switch of the heuristic is a contestant by its field name, on
// or off, alone or with others, and changes nothing else.
func TestSwitchContestants(t *testing.T) {
	def := reflect.ValueOf(heuristic.DefaultConfig())
	on, off := "", ""
	for i := range def.NumField() {
		if def.Field(i).Kind() != reflect.Bool {
			continue
		}
		name := def.Type().Field(i).Name
		if def.Field(i).Bool() {
			on = name
		} else {
			off = name
		}
		word := map[bool]string{true: "without:", false: "with:"}[def.Field(i).Bool()]
		spec, err := ParseContestant("heuristic-" + word + name)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if spec.Tier != tiers.Heuristic || spec.Contestant() != "heuristic-"+word+name {
			t.Errorf("%s parsed as %+v", name, spec)
		}
		cfg := Config{Seats: []SeatSpec{spec, {Tier: tiers.Heuristic}}, Games: 1}
		if err := cfg.Validate(); err != nil {
			t.Errorf("%s refused: %v", spec.Contestant(), err)
		}
		got, _, _ := switchVariant(spec.Variant)
		gv := reflect.ValueOf(got)
		for j := range gv.NumField() {
			if gv.Field(j).Kind() == reflect.Bool && (gv.Field(j).Bool() != def.Field(j).Bool()) != (i == j) {
				t.Fatalf("%s: field %s = %t", spec.Contestant(), def.Type().Field(j).Name, gv.Field(j).Bool())
			}
		}
	}
	if on == "" || off == "" {
		t.Fatalf("no switch on (%q) or none off (%q) to test with", on, off)
	}

	if _, err := ParseContestant("heuristic-without:PlanTurnMana+PriceExert"); err != nil {
		t.Errorf("two switches at once: %v", err)
	}
	for _, bad := range []string{
		"heuristic-without:", "heuristic-without:NoSuchSwitch", "heuristic-with:NoSuchSwitch",
		"heuristic-with:" + on, "heuristic-without:" + off,
		"heuristic-without:PlanTurnMana+PlanTurnMana", "random-without:PlanTurnMana",
	} {
		if spec, err := ParseContestant(bad); err == nil {
			t.Errorf("%q was accepted as %+v", bad, spec)
		}
	}
	bad := Config{Seats: []SeatSpec{{Tier: tiers.Heuristic, Variant: "without:NoSuchSwitch"}, {Tier: tiers.Heuristic}}, Games: 1}
	if err := bad.Validate(); err == nil {
		t.Error("Validate accepted a switch that does not exist")
	}
}

// The seat a "without:" contestant gets is the one its hand-registered twin gets.
func TestSwitchContestantMatchesItsNamedTwin(t *testing.T) {
	twin := heuristic.DefaultConfig()
	twin.PlanTurnMana = false
	got, ok, err := switchVariant("without:PlanTurnMana")
	if !ok || err != nil {
		t.Fatalf("ok %t, err %v", ok, err)
	}
	if !reflect.DeepEqual(got, twin) {
		t.Error("without:PlanTurnMana differs from heuristic-noplan's config")
	}
}
