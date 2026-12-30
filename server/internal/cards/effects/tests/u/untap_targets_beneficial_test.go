package testsu

import (
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// untap_targets_beneficial_test.go — #6699 (look40): an activated row
// whose whole effect untaps one target permanent helps what it picks, so
// its clause is declared Beneficial (effects.Beneficial, #6572). Left
// undeclared, a bot prices an opponent's pick as a removal target: D'Vana
// Tendi untapped heuristic2's tapped Lotus Cobra in its own upkeep,
// handing the defender a blocker (judged-68f374fa-1524-s3), where Kiora's
// Follower's identical row was already declared (#6715).
//
// TestUntapOneTargetRowsAreBeneficial holds the catalog to it: every own
// activated row whose label's effect is "Untap [another] target <kind>."
// (an "Activate only …" restriction allowed) and that may pick a
// permanent its controller doesn't control declares its clause
// Beneficial. A "you control" clause can't pick an opponent's, so it may
// stay undeclared.

// untapOneTargetEffect is heuristic.untapPermanentEffect's reading of an
// ability text that only untaps one target permanent.
var untapOneTargetEffect = regexp.MustCompile(`^untap (?:another )?target [a-z ]+?\.?(?: activate only [^.]*\.?)?$`)

// untapOneTargetLabel reports whether a row label's effect, after its
// "<name> — " prefix and its cost, only untaps one target permanent that
// need not be the controller's own.
func untapOneTargetLabel(label string) bool {
	l := strings.ToLower(strings.TrimSpace(label))
	if i := strings.Index(l, "\u2014 "); i >= 0 {
		l = l[i+len("\u2014 "):]
	}
	if i := strings.Index(l, ": "); i >= 0 {
		l = l[i+2:]
	}
	l = strings.TrimSpace(l)
	if strings.Contains(l, " and ") || strings.Contains(l, "attacking") || strings.Contains(l, "you control") {
		return false
	}
	return untapOneTargetEffect.MatchString(l)
}

func TestUntapOneTargetRowsAreBeneficial(t *testing.T) {
	var missing []string
	n := 0
	for id, packed := range effects.Registry {
		spec := packed.Spec()
		for i := range spec.Activated {
			ab := spec.Activated[i]
			if ab.Targets == nil || !untapOneTargetLabel(ab.Label) {
				continue
			}
			n++
			if !ab.Targets.Beneficial {
				missing = append(missing, spec.Name+" ("+id+"): "+ab.Label)
			}
		}
	}
	sort.Strings(missing)
	for _, m := range missing {
		t.Errorf("untap row not declared Beneficial: %s", m)
	}
	// D'Vana Tendi, Kiora's Follower, Tidewater Minion, Voltaic Key and
	// the land untappers are among them: a reading that matches far fewer
	// has lost its rows, not its gaps.
	if n < 40 {
		t.Errorf("only %d untap-one-target rows matched; the label reading has drifted", n)
	}
}

// The reading's edges: a row that untaps the controller's own, or does
// more than untap, is out of scope.
func TestUntapOneTargetLabelReading(t *testing.T) {
	for label, want := range map[string]bool{
		"{T}: Untap another target permanent.": true,
		"{1}, {T}: Untap target artifact.":     true,
		"Mage Hand — {T}: Untap target permanent not named Clever Conjurer. Activate only as a sorcery.": true,
		"{T}: Untap another target permanent you control.":                                               false,
		"{T}: Untap target attacking creature you control and remove it from combat.":                    false,
		"{T}: Untap target creature and it gains vigilance until end of turn.":                           false,
		"{T}: Tap target creature.": false,
	} {
		if got := untapOneTargetLabel(label); got != want {
			t.Errorf("untapOneTargetLabel(%q) = %v, want %v", label, got, want)
		}
	}
}
