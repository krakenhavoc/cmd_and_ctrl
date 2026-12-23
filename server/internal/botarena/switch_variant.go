package botarena

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// Every heuristic switch is a contestant without being registered anywhere
// (#7514):
//
//	heuristic-without:BlockCalmTrade     today's heuristic with it off
//	heuristic-with:PriceRampCurve        today's heuristic with it on
//	heuristic-without:SwitchA+SwitchB    several at once
//
// A name is a bool field of heuristic.Config, spelled as the field is. The
// hand-registered variants in arena.go keep their names; a new switch needs
// none, so two branches that each add one no longer edit the same lines.
const (
	variantWithout = "without:"
	variantWith    = "with:"
)

// switchVariant is the config a "without:" or "with:" variant plays. ok is
// false when v is not of that form. A switch that already has the asked
// value is an error: the run would compare the heuristic with itself.
func switchVariant(v string) (cfg heuristic.Config, ok bool, err error) {
	names, without := strings.CutPrefix(v, variantWithout)
	if !without {
		var with bool
		if names, with = strings.CutPrefix(v, variantWith); !with {
			return heuristic.Config{}, false, nil
		}
	}
	cfg = heuristic.DefaultConfig()
	fields := reflect.ValueOf(&cfg).Elem()
	seen := map[string]bool{}
	for _, name := range strings.Split(names, "+") {
		f := fields.FieldByName(name)
		if !f.IsValid() || f.Kind() != reflect.Bool || !f.CanSet() {
			return cfg, true, fmt.Errorf("botarena: %q is not a switch of heuristic.Config", name)
		}
		if seen[name] {
			return cfg, true, fmt.Errorf("botarena: %s is named twice", name)
		}
		seen[name] = true
		if f.Bool() == !without {
			return cfg, true, fmt.Errorf("botarena: %s is already %t in today's heuristic", name, !without)
		}
		f.SetBool(!without)
	}
	return cfg, true, nil
}

// parseSwitchContestant reads a "heuristic-without:" or "heuristic-with:"
// contestant name.
func parseSwitchContestant(s string) (SeatSpec, bool, error) {
	v, ok := strings.CutPrefix(s, string(tiers.Heuristic)+"-")
	if !ok {
		return SeatSpec{}, false, nil
	}
	if _, ok, err := switchVariant(v); !ok || err != nil {
		return SeatSpec{}, ok, err
	}
	return SeatSpec{Tier: tiers.Heuristic, Variant: v}, true, nil
}
