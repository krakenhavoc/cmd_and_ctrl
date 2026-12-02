package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Akki Coalflinger — Creature — Goblin Shaman {1}{R}{R}, 2/2 (Champions of
// Kamigawa, S82 #5603):
//
//	"First strike
//	 {R}, {T}: Attacking creatures gain first strike until end of turn."
//
// The ability is Headlong Rush's: the attacking creatures there are as it
// resolves gain the keyword for the turn (CR 611.2c: the set is fixed at
// resolution, so a creature that attacks later does not get it).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "96de29a1-3178-4c8b-a67b-ab0262442cb6",
		Name:            "Akki Coalflinger",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{R}, {T}: Attacking creatures gain first strike until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerCombatGrant},
			Cost:    effects.Plus(effects.ManaCost("{R}"), effects.TapCost()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.GrantKeywordUntilEOT{
					Match:    effects.And(effects.Creature(), effects.AttackingCreature()),
					Keywords: []string{"first strike"},
					Label:    "Akki Coalflinger — first strike",
				}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
