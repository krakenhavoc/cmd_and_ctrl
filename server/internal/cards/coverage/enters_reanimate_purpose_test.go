package coverage

import (
	"regexp"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// enters_reanimate_purpose_test.go — #7900: Purpose.EntersReanimates is
// held to the printed words in both directions, and so are
// EntersReanimatesLosesLife and (#8238) EntersReanimatesAnyGraveyard.

// entersReanimateWords is a creature's enters trigger that returns one
// target creature card from its controller's graveyard to the
// battlefield, with no narrower clause, after an ability word if it has
// one (Sister Hospitaller's Medicus Ministorum); its group is what follows.
var entersReanimateWords = regexp.MustCompile(`(?m)^(?:[^\n—]+ — )?When this creature enters, return (?:up to one )?target creature card from your graveyard to the battlefield([^\n]*)$`)

// entersReanimateAnyWords is an enters trigger that puts one target
// creature card from any graveyard onto the battlefield under its
// controller's control (#8238): Necromancy, after its "if it's on the
// battlefield, it becomes an Aura" clause.
var entersReanimateAnyWords = regexp.MustCompile(`(?m)^When this (?:creature|enchantment) enters, (?:if it's on the battlefield, [^\n]*?)?(?:[Pp]ut|[Rr]eturn) target creature card from a graveyard onto the battlefield under your control`)

func TestEntersReanimatesMatchesThePrintedCard(t *testing.T) {
	fx := loadOracleFixture(t)
	declared := 0
	for _, spec := range effects.All() {
		base, _, _ := strings.Cut(spec.OracleID, "#")
		got, loses, anyYard := spec.Purpose.EntersReanimates, spec.Purpose.EntersReanimatesLosesLife, spec.Purpose.EntersReanimatesAnyGraveyard
		if got != "" {
			declared++
		}
		card, ok := fx[base]
		if !ok {
			if got != "" || loses || anyYard {
				t.Errorf("%s declares EntersReanimates %q and has no oracle fixture", spec.Name, got)
			}
			continue
		}
		want, wantLoses, wantAny := "", false, false
		for _, f := range card.AllFaces() {
			if m := entersReanimateWords.FindStringSubmatch(f.Text); m != nil {
				want = "creature"
				wantLoses = strings.Contains(m[1], "You lose life equal to that card's mana value")
			}
			if entersReanimateAnyWords.MatchString(f.Text) {
				want, wantAny = "creature", true
			}
		}
		if got != want || loses != wantLoses || anyYard != wantAny {
			t.Errorf("%s declares EntersReanimates %q (loses life %v, any graveyard %v), its printed enters trigger gives %q (%v, %v)", spec.Name, got, loses, anyYard, want, wantLoses, wantAny)
		}
	}
	if declared == 0 {
		t.Error("no card declares EntersReanimates")
	}
}
