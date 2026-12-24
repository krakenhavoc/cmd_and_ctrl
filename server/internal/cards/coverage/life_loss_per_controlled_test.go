package coverage

import (
	"regexp"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// printedCountedLoss is a target's life loss counted from one subtype its
// controller controls.
var printedCountedLoss = regexp.MustCompile(`target (?:opponent|player) loses 1 life for each ([a-z]+) you control\.`)

// TestLifeLossPerControlledMatchesThePrintedCard holds
// TargetPurpose.LifeLossPerControlled (#7584) to the printed card, both
// ways.
func TestLifeLossPerControlledMatchesThePrintedCard(t *testing.T) {
	fx := loadOracleFixture(t)
	declared := 0
	for _, s := range effects.All() {
		base, _, _ := strings.Cut(s.OracleID, "#")
		card, ok := fx[base]
		if !ok {
			continue
		}
		want := ""
		for _, f := range card.AllFaces() {
			if f.Name != s.Name && len(card.AllFaces()) > 1 {
				continue
			}
			if m := printedCountedLoss.FindStringSubmatch(strings.ToLower(f.Text)); m != nil {
				want = m[1]
			}
		}
		got := ""
		read := func(p game.Purpose) {
			for _, e := range p.Targets.List() {
				if e.LifeLossPerControlled != "" {
					got = e.LifeLossPerControlled
				}
			}
		}
		read(s.Purpose)
		for _, a := range s.Activated {
			read(a.Purpose)
		}
		for _, a := range s.Triggered {
			read(a.Purpose)
		}
		if got != want {
			t.Errorf("%s declares LifeLossPerControlled %q, the card prints %q", s.Name, got, want)
		}
		if want != "" {
			declared++
		}
	}
	if declared == 0 {
		t.Fatal("no catalog card prints it: the guard reads nothing")
	}
}
