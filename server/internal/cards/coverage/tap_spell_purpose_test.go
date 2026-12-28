package coverage

import (
	"regexp"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/oracletext"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// printedTapSpell is an instant's or sorcery's first line whose first
// instruction only taps its target creatures. The rest of the line is $1.
var printedTapSpell = regexp.MustCompile(`^tap (?:up to (?:one|two|three|four) |one or two |x )?target creatures?(?: you don't control| without [a-z]+)?\.(.*)$`)

// tapSpellGoesOn is what makes the instruction after the tap change the tapped
// creature, or deal damage by it: such a spell doesn't declare it only taps.
var tapSpellGoesOn = regexp.MustCompile(`untap step|stun counter|that creature|those creatures|it deals|it doesn't|they don't|deals \d+ damage|target player|attached to it`)

// TestTapSpellsDeclareTheirTaps holds the spells that say `taps` for their
// targets (#9479) to the printed cards, both ways: a spell declares it when
// tapping is all it does to its target creatures.
func TestTapSpellsDeclareTheirTaps(t *testing.T) {
	fx := loadOracleFixture(t)
	declared := 0
	for _, s := range effects.All() {
		base, _, _ := strings.Cut(s.OracleID, "#")
		card, ok := fx[base]
		if !ok {
			continue
		}
		want := false
		for _, f := range card.AllFaces() {
			if f.Name != s.Name && len(card.AllFaces()) > 1 {
				continue
			}
			text := strings.ToLower(oracletext.StripReminder(f.Text))
			first, rest, _ := strings.Cut(text, "\n")
			if m := printedTapSpell.FindStringSubmatch(strings.TrimSpace(first)); m != nil {
				want = !tapSpellGoesOn.MatchString(m[1] + "\n" + rest)
			}
		}
		got := false
		for _, e := range s.Purpose.Targets.List() {
			got = got || e.Taps == game.TapEffectTap
		}
		if got != want {
			t.Errorf("%s declares that it only taps its targets: %v, the printed card says %v", s.Name, got, want)
		}
		if got {
			declared++
		}
	}
	if declared == 0 {
		t.Error("no spell declares a tap")
	}
}
