package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

const beeBeeGunFightGrant = "bee-bee-gun/2-fight"

// Bee-Bee Gun — Artifact — Contraption (Unstable, S82 GAP7 f144, #6479):
//
//	"Whenever you crank this Contraption, until end of turn, target creature
//	 gains "{2}: This creature fights another target creature.""
//
// A layer 6 grant of an ordinary activated ability (ADR 0093), until end
// of turn; the fight is Setessan Tactics' (B30SourceFightsFirstLegalTarget,
// CR 701.14).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bf512ea8-c6e5-452f-a52b-e981a1bb2076",
		Name:         "Bee-Bee Gun",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: beeBeeGunFightGrant,
			Activated: []effects.ActivatedAbility{{
				Label:   "{2}: This creature fights another target creature.",
				Cost:    game.AbilityCost{Mana: "{2}"},
				Purpose: game.Purpose{Answers: game.AnswerRemove},
				Targets: effects.Another(effects.TargetCreature("another target creature")),
				Effect:  effects.B30SourceFightsFirstLegalTarget,
			}},
			Text: "{2}: This creature fights another target creature.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverYouCrankThis("Bee-Bee Gun", beeBeeGunResolve), effects.TargetCreature("target creature")),
		},
	})
}

func beeBeeGunResolve(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	t, ok := ctx.ClauseTarget(0)
	if !ok {
		return nil
	}
	return effects.GrantAbilitiesFor{Target: t.ID, Keys: []string{beeBeeGunFightGrant}, Label: "Bee-Bee Gun — {2}: fights another target creature"}.Apply(ctx)
}
