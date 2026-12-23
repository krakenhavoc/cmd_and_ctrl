package testsav

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #7447 (#3615 judged43): backup's "put a +1/+1 counter on target
// creature" (CR 702.165a) helps what it picks, so the clause every backup
// creature shares (effects.BackupAlso) is declared Beneficial, and a bot
// puts the counter on its own creature. Bola Slinger's went on an
// opponent's 6/6 flier.
func TestBackupClauseIsBeneficial(t *testing.T) {
	for _, oracle := range []string{
		"6ff995f9-080d-4316-8fbe-39bf195db91b", // Bola Slinger
		"f74888ee-5086-49a6-ae74-fd9894f46332", // Bright-Palm, Soul Awakener
		"6a871d70-a46d-4357-8c7d-876f7a004eb7", // Mirror-Style Master
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Fatalf("%s is not registered", oracle)
		}
		found := 0
		for _, tr := range spec.Triggered {
			if tr.Keyword != game.KeywordBackup || tr.Targets == nil {
				continue
			}
			for _, c := range tr.Targets.Clauses() {
				found++
				if !c.Beneficial || c.Harmful {
					t.Errorf("%s: backup clause %q is not declared Beneficial", spec.Name, c.Label)
				}
			}
		}
		if found != 1 {
			t.Errorf("%s: found %d backup clauses, want 1", spec.Name, found)
		}
	}
}
