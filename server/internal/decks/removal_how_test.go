package decks

import (
	"regexp"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

var (
	// opensByRemoving is a row's rules text, its cost cut off, that opens by
	// destroying or exiling its targets.
	opensByRemoving = regexp.MustCompile(`^(Destroy|Exile) (?:another |up to \w+ |X )?target `)
	// removalQualified marks one whose target may stay, come back or go only
	// later, or isn't a permanent.
	removalQualified = regexp.MustCompile(`(?i)\b(?:unless|returns?|at end of combat|spell|card from)\b`)
)

// TestActivatedRemovalDeclaresHow (#9574): an activated row that declares
// `remove` and opens by exiling its targets declares RemovesByExile, and one
// that opens by destroying them DestroysTarget, granted rows included. No
// other row with `remove` declares either. A loyalty row declares no
// answers (ADR 0142), so it is left out.
func TestActivatedRemovalDeclaresHow(t *testing.T) {
	declared := 0
	for _, spec := range effects.All() {
		rows := append([]effects.ActivatedAbility(nil), spec.Activated...)
		for _, grant := range spec.Grants {
			rows = append(rows, grant.Activated...)
		}
		for _, row := range rows {
			if row.Purpose.Answers&game.AnswerRemove == 0 || row.Targets == nil || row.Cost.Loyalty != nil {
				continue
			}
			text := row.Label[strings.Index(row.Label, ": ")+1:]
			text = strings.TrimSpace(text)
			verb := ""
			if m := opensByRemoving.FindStringSubmatch(text); m != nil && !removalQualified.MatchString(text) {
				verb = m[1]
				declared++
			}
			if got, want := row.Purpose.RemovesByExile, verb == "Exile"; got != want {
				t.Errorf("%s: %q: RemovesByExile is %v, want %v", spec.Name, row.Label, got, want)
			}
			if got, want := row.Purpose.DestroysTarget, verb == "Destroy"; got != want {
				t.Errorf("%s: %q: DestroysTarget is %v, want %v", spec.Name, row.Label, got, want)
			}
		}
	}
	if declared < 100 {
		t.Errorf("only %d rows open by removing their target; the pattern has stopped matching", declared)
	}
}
