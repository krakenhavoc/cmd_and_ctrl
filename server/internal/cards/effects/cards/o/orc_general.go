package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Orc General — Creature — Orc Warrior {2}{R}, 2/2 (The Dark, S82 OLD b859, #5638):
//
//	"{T}, Sacrifice another Orc or Goblin: Other Orc creatures get +1/+1 until end of turn."
//
// The sacrifice is a cost (CR 602.2b) and must be another Orc or Goblin, never the General itself. The
// bonus goes to the Orc creatures on the battlefield as the ability resolves (CR 611.2c), whoever
// controls them, the General included only if it is "other" than itself, which it never is. The {T}
// keeps it off the turn it arrives (CR 302.6).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1f696446-30ba-42ab-b4fc-ee9c956b0a62",
		Name:         "Orc General",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}, Sacrifice another Orc or Goblin: Other Orc creatures get +1/+1 until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerSacOutlet},
			Cost: game.AbilityCost{
				Tap: true,
				SacrificeOther: effects.Another(effects.SacrificeSpec("another Orc or Goblin",
					effects.Or(effects.Subtype("Orc"), effects.Subtype("Goblin")))),
			},
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.BoostUntilEOT{
					Match:     effects.And(effects.Creature(), effects.Subtype("Orc"), effects.OtherThan(item.SourceCardID)),
					Power:     1,
					Toughness: 1,
					Label:     "Orc General — other Orcs get +1/+1 until end of turn",
				}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
