package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// B.F.M. (Big Furry Monster) — the right half (Unglued #29), {B}x15,
// 99/99, "Scariest Creature You'll Ever See". The card and the reading
// are described on the left half (b_f_m_big_furry_monster.go). This half
// is the one cast: only with the left half in the same hand, which then
// joins the spell.
func init() {
	effects.Register(effects.Spec{
		OracleID:              bfmRight,
		Name:                  "B.F.M. (Big Furry Monster)",
		Completeness:          effects.CompletenessFull,
		Caveats:               []string{bfmReading},
		CaveatIsReading:       true,
		CastsTogetherWith:     bfmLeft,
		CastsTogetherTypeLine: bfmTypeLine,
		CastCondition:         effects.CastsTogetherCondition,
		CastConditionLabel:    "You must cast both B.F.M. cards to put B.F.M. onto the battlefield.",
	})
}
