package coverage

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/oracletext"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// surveil_growth_purpose_test.go — #7150: what an instant surveils, and the
// "whenever you surveil" rows that grow their source, are held to the
// printed words.

var (
	surveilSentence = regexp.MustCompile(`^Surveil (\d+)\b`)
	surveilGrows    = regexp.MustCompile(`^Whenever you surveil, put a \+1/\+1 counter on [^,]+\.$`)
)

func TestSurveilDeclarationsMatchTheOracleText(t *testing.T) {
	fx := loadOracleFixture(t)
	spells, growers := 0, 0
	for _, spec := range effects.All() {
		card, ok := fx[strings.Split(spec.OracleID, "#")[0]]
		if !ok {
			if spec.Purpose.Surveil != 0 {
				t.Errorf("%s declares Surveil and has no oracle fixture", spec.Name)
			}
			continue
		}
		surveils, grows := 0, false
		for _, f := range card.AllFaces() {
			for _, line := range strings.Split(f.Text, "\n") {
				line = strings.TrimSpace(oracletext.StripReminder(line))
				if m := surveilSentence.FindStringSubmatch(line); m != nil {
					surveils, _ = strconv.Atoi(m[1])
				}
				grows = grows || surveilGrows.MatchString(line)
			}
		}
		if n := spec.Purpose.Surveil; n != 0 {
			spells++
			if n != surveils {
				t.Errorf("%s declares Surveil %d, its printed text gives %d", spec.Name, n, surveils)
			}
		}
		declared := false
		for _, tr := range spec.Triggered {
			if tr.Purpose.Fires == game.FiresYouSurveil {
				declared = declared || tr.Purpose.SourceCounters == 1
			}
		}
		if declared {
			growers++
		}
		if declared != grows {
			t.Errorf("%s declares a you_surveil counter %v, its printed text gives %v", spec.Name, declared, grows)
		}
	}
	if spells == 0 || growers == 0 {
		t.Errorf("%d cards declare Surveil and %d a you_surveil counter, want some of each", spells, growers)
	}
}
