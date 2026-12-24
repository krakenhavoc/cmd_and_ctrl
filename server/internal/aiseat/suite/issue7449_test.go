package suite

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestForayOfOrcsPicksWhatTheArmyKills pins #7449
// (Config.AmassedArmyDamagePicks): Foray of Orcs' reflexive damage is the
// 2/2 Army's 2, so it goes at Xorn 3/2 and Audacious Infiltrator 3/1, not
// at Aurora Phoenix 5/3 or Goldspan Dragon 4/4, which survive it; where
// it kills nothing it does not name Ludevic, whose ward taxes it.
func TestForayOfOrcsPicksWhatTheArmyKills(t *testing.T) {
	for _, id := range []string{"judged-53f50caf-1389-s3", "judged-1bc0890e-652-s1", "judged-1b7d4b2c-1857-s2"} {
		p := loadJudged43(t, id)
		if r := agreesWith(t, p, nil); r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q (%s)", id, r.Label, r.Reason)
		}
		if id == "judged-1b7d4b2c-1857-s2" {
			continue // the old price agreed here too
		}
		cfg := heuristic.DefaultConfig()
		cfg.AmassedArmyDamagePicks = false
		if r := agreesWith(t, p, &cfg); r.Outcome == OutcomeAgree {
			t.Errorf("%s: with AmassedArmyDamagePicks off it still agrees; the switch is not what fixes it", id)
		}
	}
}
