package coverage

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/oracletext"
)

// printedOpponentsShrink is a whole static line that shrinks every creature
// the opponents control, after an ability word if it has one. A longer line
// ("... until end of turn") is a one-shot effect and does not match.
var printedOpponentsShrink = regexp.MustCompile(`^(?:.+ \x{2014} )?creatures your opponents control get [-\x{2212}]\d+/[-\x{2212}](\d+)\.$`)

// TestOpponentsCreaturesShrinkMatchesThePrintedCard holds
// Purpose.OpponentsCreaturesShrink (#7150) to the printed card, both ways: a
// catalog card that prints the static declares its toughness, and no other
// card declares one.
func TestOpponentsCreaturesShrinkMatchesThePrintedCard(t *testing.T) {
	fx := loadOracleFixture(t)
	declared := 0
	for _, s := range effects.All() {
		base, _, _ := strings.Cut(s.OracleID, "#")
		card, ok := fx[base]
		if !ok {
			continue
		}
		want := 0
		for _, f := range card.AllFaces() {
			if f.Name != s.Name && len(card.AllFaces()) > 1 {
				continue
			}
			for _, line := range strings.Split(f.Text, "\n") {
				if m := printedOpponentsShrink.FindStringSubmatch(strings.ToLower(strings.TrimSpace(oracletext.StripReminder(line)))); m != nil {
					n, _ := strconv.Atoi(m[1])
					want += n
				}
			}
		}
		if got := s.Purpose.OpponentsCreaturesShrink; got != want {
			t.Errorf("%s declares OpponentsCreaturesShrink %d, the card prints %d", s.Name, got, want)
		}
		if want > 0 {
			declared++
		}
	}
	if declared == 0 {
		t.Fatal("no catalog card prints the static: the guard reads nothing")
	}
}
