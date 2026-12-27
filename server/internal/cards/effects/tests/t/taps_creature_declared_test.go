package testst

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// taps_creature_declared_test.go is #8258: an activated row whose whole
// effect is "tap target creature" declares Purpose.TapsCreature, so smart
// auto-pass stops for it only around combat (the owner's decision of
// 2026-12-27), and a row that does anything more does not.

// tapCreatureLabel splits a row's label into what it taps and the rest of
// its text after that sentence.
var tapCreatureLabel = regexp.MustCompile(`: Tap (?:another |two |up to \w+ |X )?target ([^.]*)\.\s*(.*)$`)

// onlyTapsACreature reads a label: one sentence that taps a creature (or a
// creature of some type), then at most a cost or timing rider.
func onlyTapsACreature(label string) bool {
	m := tapCreatureLabel.FindStringSubmatch(strings.Join(strings.Fields(label), " "))
	if m == nil {
		return false
	}
	what, rest := m[1], m[2]
	if !strings.Contains(what, "creature") && what != "Wall" && what != "Spirit" {
		return false
	}
	for _, more := range []string{"artifact", "land", "permanent", "planeswalker", "blocking", "attacking", " and ", "then "} {
		if strings.Contains(what, more) {
			return false
		}
	}
	return rest == "" || strings.HasPrefix(rest, "This ability costs ") ||
		(strings.HasPrefix(rest, "Activate only if ") && strings.Count(rest, ".") == 1)
}

// tapsCreatureLeftOut are the rows onlyTapsACreature reads that keep their
// old windows, with why.
var tapsCreatureLeftOut = map[string]string{
	"Piercing Rays":   "forecast: activated only during its owner's upkeep, never in a window the decision keeps",
	"Plumes of Peace": "forecast, as Piercing Rays",
}

func TestTapCreatureRowsDeclareTapsCreature(t *testing.T) {
	var missing, wrong []string
	n := 0
	for _, key := range effectstest.ProductionDefKeys {
		d := effects.Defs[key]
		if d == nil {
			continue
		}
		// A card's name, or the key of a token's or a granted bundle's rows.
		name := key
		if packed, ok := effects.Registry[key]; ok {
			name = packed.Spec().Name
		}
		for i := range d.Activated {
			ab := d.Activated[i]
			line := name + " " + strconv.Itoa(i) + " " + ab.Label
			if ab.Purpose.TapsCreature {
				n++
			}
			want := onlyTapsACreature(ab.Label) && !ab.SorcerySpeed && ab.Cost.Loyalty == nil && ab.Modes == nil &&
				tapsCreatureLeftOut[name] == ""
			switch {
			case want && !ab.Purpose.TapsCreature:
				missing = append(missing, line)
			case !want && ab.Purpose.TapsCreature:
				wrong = append(wrong, line)
			}
		}
	}
	sort.Strings(missing)
	sort.Strings(wrong)
	if len(missing) > 0 {
		t.Errorf("%d rows only tap a creature and don't declare it (Purpose: effects.TapsCreature(), #8258):\n  %s", len(missing), strings.Join(missing, "\n  "))
	}
	if len(wrong) > 0 {
		t.Errorf("%d rows declare TapsCreature and do more than tap a creature:\n  %s", len(wrong), strings.Join(wrong, "\n  "))
	}
	if n == 0 {
		t.Error("no row declares TapsCreature")
	}
	t.Logf("%d rows declare TapsCreature", n)
}
