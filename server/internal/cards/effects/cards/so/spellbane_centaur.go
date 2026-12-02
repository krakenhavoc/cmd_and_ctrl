package cardsso

import (
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Spellbane Centaur — Creature — Centaur {2}{G}, 3/2 (Odyssey, #5613):
//
//	"Creatures you control can't be the targets of blue spells or abilities from
//	 blue sources."
//
// Gaea's Revenge's targeting restriction widened from the Centaur to every
// creature its controller controls (itself included), and narrowed to blue by
// the colors of the targeting spell or ability's source, read as it is now or
// as it last existed (CR 608.2h). Whoever controls the blue source, the
// controller's own included.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "81de0cb1-6665-41eb-8dfc-bb30192e1359",
		Name:         "Spellbane Centaur",
		Completeness: effects.CompletenessFull,
		TargetingRestrictions: []game.TargetingRestriction{{
			Label: "Creatures you control can't be the targets of blue spells or abilities from blue sources.",
			Zones: []game.ZoneKind{game.ZoneBattlefield},
			Forbids: func(q game.TargetingQuery) bool {
				if !q.Card.IsCreature() || q.Card.Controller != q.Source.Controller || q.Controller == uuid.Nil {
					return false
				}
				ch := q.By.Characteristics()
				if ch == nil {
					return false
				}
				for _, c := range ch.Colors {
					if strings.EqualFold(c, "U") || strings.EqualFold(c, "blue") {
						return true
					}
				}
				return false
			},
		}},
	})
}
