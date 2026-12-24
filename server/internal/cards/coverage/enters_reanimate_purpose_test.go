package coverage

import (
	"regexp"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// enters_reanimate_purpose_test.go — #7900: Purpose.EntersReanimates is
// held to the printed words in both directions, and so is
// EntersReanimatesLosesLife.

// entersReanimateWords is a creature's enters trigger that returns one
// target creature card from its controller's graveyard to the
// battlefield, with no narrower clause, after an ability word if it has
// one (Sister Hospitaller's Medicus Ministorum); its group is what follows.
var entersReanimateWords = regexp.MustCompile(`(?m)^(?:[^\n—]+ — )?When this creature enters, return (?:up to one )?target creature card from your graveyard to the battlefield([^\n]*)$`)

func TestEntersReanimatesMatchesThePrintedCard(t *testing.T) {
	fx := loadOracleFixture(t)
	declared := 0
	for _, spec := range effects.All() {
		base, _, _ := strings.Cut(spec.OracleID, "#")
		got, loses := spec.Purpose.EntersReanimates, spec.Purpose.EntersReanimatesLosesLife
		if got != "" {
			declared++
		}
		card, ok := fx[base]
		if !ok {
			if got != "" || loses {
				t.Errorf("%s declares EntersReanimates %q and has no oracle fixture", spec.Name, got)
			}
			continue
		}
		want, wantLoses := "", false
		for _, f := range card.AllFaces() {
			if m := entersReanimateWords.FindStringSubmatch(f.Text); m != nil {
				want = "creature"
				wantLoses = strings.Contains(m[1], "You lose life equal to that card's mana value")
			}
		}
		if got != want || loses != wantLoses {
			t.Errorf("%s declares EntersReanimates %q (loses life %v), its printed enters trigger gives %q (%v)", spec.Name, got, loses, want, wantLoses)
		}
	}
	if declared == 0 {
		t.Error("no card declares EntersReanimates")
	}
}
