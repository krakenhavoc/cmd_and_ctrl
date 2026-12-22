package decks

import (
	"regexp"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// anthem_test.go — #7214, ADR 0242: every curated deck's lord declares
// its anthem, so the view lists what it reaches and the bot prices
// removing it. A flat layer-7c "… get +N/+N." static with no Anthem is a
// lord the bot prices as its body.
var flatAnthemLabel = regexp.MustCompile(`(?i)(?:^gives|\bget) \+(\d+)/\+(\d+)(?: while [a-z ]+)?\.$`)

func TestCuratedLordsDeclareTheirAnthem(t *testing.T) {
	for _, d := range All() {
		for _, c := range append([]Card{d.Commander}, d.Mainboard...) {
			if c.OracleID == "" {
				continue
			}
			spec, ok := effects.Lookup(c.OracleID)
			if !ok {
				continue
			}
			for _, s := range spec.Static {
				if s.Layer != game.Layer7PT || s.SubLayer != game.SubLayer7C_Modify || !flatAnthemLabel.MatchString(s.Label) {
					continue
				}
				if s.Anthem == nil {
					t.Errorf("%s (%s): %q declares no Anthem; set it with effects.AnthemOf", c.Name, d.ID, s.Label)
				}
			}
		}
	}
}
