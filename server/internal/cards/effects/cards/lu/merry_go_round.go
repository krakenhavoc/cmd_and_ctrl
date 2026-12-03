package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Merry-Go-Round — Artifact — Attraction (Unfinity):
//
//	"Visit — Creatures you control with power 2 or less gain
//	 horsemanship until end of turn. (They can't be blocked except by
//	 creatures with horsemanship.)"
//
// A visit ability (CR 702.159a). The set is fixed as it resolves (CR
// 611.2c): a creature that enters afterwards, or whose power drops
// later, is not added or removed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fab271da-bc9b-44fa-b3db-fb2dfd2724b0",
		Name:         "Merry-Go-Round",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Visit("Merry-Go-Round", effects.Do(effects.GrantKeywordUntilEOT{
				Match:    effects.And(effects.Creature(), effects.YouControl(), effects.PowerLE(2)),
				Keywords: []string{"horsemanship"},
				Label:    "Merry-Go-Round — creatures you control with power 2 or less gain horsemanship",
			})),
		},
	})
}
