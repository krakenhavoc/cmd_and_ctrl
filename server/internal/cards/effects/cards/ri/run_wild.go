package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Run Wild — Instant {G} (Onslaught, S82, #5610):
//
//	"Until end of turn, target creature gains trample and "{G}: Regenerate
//	 this creature.""
//
// One effect, one timestamp (GrantAbilitiesFor.Also): the keyword rides
// beside a layer-6 bundle carrying the regeneration row, whose "this
// creature" is the recipient.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "91d69d6a-3832-4d20-a02b-1e83c08ac723",
		Name:         "Run Wild",
		Purpose:      game.Purpose{Answers: game.AnswerSurvive | game.AnswerCombatGrant},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		Grants: []effects.AbilityGrant{{
			Key:       runWildGrant,
			Activated: []effects.ActivatedAbility{effects.RegenerateThisRow("{G}")},
			Text:      "{G}: Regenerate this creature.",
		}},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			for _, t := range ctx.LegalTargets() {
				if t.Kind != game.TargetCard {
					continue
				}
				return effects.GrantAbilitiesFor{
					Target: t.ID,
					Keys:   []string{runWildGrant},
					Also:   []game.Mod{game.AddKeywordsMod("trample")},
					Label:  "Run Wild — trample and regeneration",
				}.Apply(ctx)
			}
			return nil
		},
	})
}

const runWildGrant = "run-wild/regenerate"
