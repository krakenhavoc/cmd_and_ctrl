package coverage

import (
	"regexp"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/oracletext"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// printedTapTrigger is a whole triggered ability that only taps, or taps or
// untaps, its target: "Whenever Merrow Reejerey's controller casts a
// Merfolk spell, you may tap or untap target permanent." A line that goes on
// ("It doesn't untap during its controller's next untap step.") has more to
// say and does not match.
var printedTapTrigger = regexp.MustCompile(`^(?:(?:• )?[a-z' ]+ — )?(?:when|whenever|at the beginning)\b[^.]*, (?:you may )?tap (or untap )?(?:up to (?:one|two|three) (?:other )?|two )?target ([^.,]*)\.$`)

// tapTriggersPrintedOtherwise only tap or untap their target, in a text the
// pattern doesn't read: an ability the card notes as it is made, and one
// after a payment ("If you do, you may tap or untap target permanent").
var tapTriggersPrintedOtherwise = map[string]game.TapEffect{
	"Aetherstorm Roc":   game.TapEffectTap, // after a payment, beside a counter on itself (#7627)
	"Catch of the Day":  game.TapEffectTap,
	"Telekinetic Bonds": game.TapEffectTapOrUntap,
}

// TestTapTriggersDeclareTheirTaps holds TargetPurpose.Taps (#7627) on a
// triggered row to the printed card, both ways.
func TestTapTriggersDeclareTheirTaps(t *testing.T) {
	fx := loadOracleFixture(t)
	declared := 0
	for _, s := range effects.All() {
		base, _, _ := strings.Cut(s.OracleID, "#")
		card, ok := fx[base]
		if !ok {
			continue
		}
		want := map[game.TapEffect]int{}
		for _, f := range card.AllFaces() {
			if f.Name != s.Name && len(card.AllFaces()) > 1 {
				continue
			}
			for _, line := range strings.Split(f.Text, "\n") {
				m := printedTapTrigger.FindStringSubmatch(strings.ToLower(strings.TrimSpace(oracletext.StripReminder(line))))
				switch {
				case m == nil || strings.Contains(m[2], " and "):
				case m[1] != "":
					want[game.TapEffectTapOrUntap]++
				default:
					want[game.TapEffectTap]++
				}
			}
		}
		if e := tapTriggersPrintedOtherwise[s.Name]; e != "" {
			want[e]++
		}
		got := map[game.TapEffect]int{}
		for _, row := range effects.LookupDefUncached(s.OracleID).Triggered {
			for _, e := range row.Purpose.Targets.List() {
				if e.Taps != "" {
					got[e.Taps]++
				}
			}
		}
		for _, e := range []game.TapEffect{game.TapEffectTap, game.TapEffectTapOrUntap} {
			if got[e] != want[e] {
				t.Errorf("%s declares %d %q triggers, the printed card has %d", s.Name, got[e], e, want[e])
			}
		}
		declared += len(got)
	}
	if declared == 0 {
		t.Error("no card declares a tap trigger")
	}
}
