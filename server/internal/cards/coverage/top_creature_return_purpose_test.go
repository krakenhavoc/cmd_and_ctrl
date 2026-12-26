package coverage

import (
	"regexp"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// top_creature_return_purpose_test.go — #8541: Purpose.
// ReturnsTopCreatureForTurn is held to the printed words in both
// directions.

// topCreatureReturnWords is a spell's "Return the top creature card of
// your graveyard to the battlefield. That creature gains haste until end
// of turn. Exile it at the beginning of the next end step." (Corpse
// Dance, Shallow Grave).
var topCreatureReturnWords = regexp.MustCompile(`(?m)^Return the top creature card of your graveyard to the battlefield\. That creature gains haste until end of turn\. Exile it at the beginning of the next end step\.$`)

func TestReturnsTopCreatureForTurnMatchesThePrintedCard(t *testing.T) {
	fx := loadOracleFixture(t)
	declared := 0
	for _, spec := range effects.All() {
		base, _, _ := strings.Cut(spec.OracleID, "#")
		got := spec.Purpose.ReturnsTopCreatureForTurn
		if got {
			declared++
		}
		card, ok := fx[base]
		if !ok {
			if got {
				t.Errorf("%s declares ReturnsTopCreatureForTurn and has no oracle fixture", spec.Name)
			}
			continue
		}
		want := false
		for _, f := range card.AllFaces() {
			want = want || topCreatureReturnWords.MatchString(f.Text)
		}
		if got != want {
			t.Errorf("%s declares ReturnsTopCreatureForTurn %v, its printed text gives %v", spec.Name, got, want)
		}
	}
	if declared == 0 {
		t.Error("no card declares ReturnsTopCreatureForTurn")
	}
}
