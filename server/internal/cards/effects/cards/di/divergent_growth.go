package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Divergent Growth — Instant {G} (Scourge, S82 older-set gap d027, #5608):
//
//	"Until end of turn, lands you control gain "{T}: Add one mana of any
//	 color.""
//
// Rain of Filth's grant of a mana ability to the lands you control as it
// resolves, with the any-color production Daily Bugle Building uses.
//
// No simplification.
func init() {
	const key = "divergent-growth/tap-for-any-color"
	effects.Register(effects.Spec{
		OracleID:     "0123b162-0413-4022-acc0-e5bd061d3fb4",
		Name:         "Divergent Growth",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue, ManaOnly: true},
		Grants: []effects.AbilityGrant{{
			Key:  key,
			Text: "{T}: Add one mana of any color.",
			Mana: []effects.ManaAbility{{
				Cost:     effects.ManaAbilityCost{Tap: true},
				Produced: "{W|U|B|R|G}",
				Label:    "{T}: Add one mana of any color.",
			}},
		}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.GrantAbilitiesFor{
				Match: effects.And(effects.Land(), effects.YouControl()),
				Keys:  []string{key},
				Label: "Divergent Growth — lands you control gain \"{T}: Add one mana of any color.\"",
			}.Apply(ctx)
		},
	})
}
