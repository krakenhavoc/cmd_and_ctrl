package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Infernal Denizen — Creature — Demon {7}{B}, 5/7 (Ice Age, S82, #5636):
//
//	"At the beginning of your upkeep, sacrifice two Swamps. If you can't, tap
//	 this creature, and an opponent may gain control of a creature you control
//	 of their choice for as long as this creature remains on the battlefield.
//	 {T}: Gain control of target creature for as long as this creature
//	 remains on the battlefield."
//
// "Sacrifice two Swamps. If you can't, …" is CR 118.12: the sacrifice is a
// cost paid as the trigger resolves, and a cost can't be paid without the
// resources to pay it fully (CR 118.3). With two or more Swamps that can be
// sacrificed, two are; with fewer, none is and the rest happens: the Denizen is
// tapped and AnOpponentMayTakeACreatureYouControlWhileThisRemains asks the
// controller for an opponent, then that opponent for a creature (or none).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2f33aced-c737-4b3c-ba25-aff7b340c2d7",
		Name:         "Infernal Denizen",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Infernal Denizen — sacrifice two Swamps; if you can't, tap it and an opponent may take a creature you control",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					spec := effects.SacrificeSpec("two Swamps", effects.Subtype("Swamp"))
					if len(g.EffectSacrificeCandidatesForEffect(item.Controller, spec)) >= 2 {
						g.PlayerSacrificesNForEffect(item.SourceCardID, item.Controller, spec, "Infernal Denizen — sacrifice two Swamps", 2)
						return nil
					}
					if effects.OnBattlefield(g, item.SourceCardID) && !ctx.IsNewSourceObjectAsThis(item.SourceCardID) {
						if err := (effects.TapTarget{Target: item.SourceCardID}).Apply(ctx); err != nil {
							return err
						}
					}
					return effects.AnOpponentMayTakeACreatureYouControlWhileThisRemains(ctx, "Infernal Denizen")
				}),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Gain control of target creature for as long as this creature remains on the battlefield.",
			Purpose: game.Purpose{Answers: game.AnswerRemove},
			Cost:    effects.TapCost(),
			Targets: effects.TargetCreature("target creature"),
			Effect: effects.GainControlOfTargetFor("Infernal Denizen — control for as long as it remains on the battlefield",
				func(ctx *effects.Context) (game.Duration, bool) {
					return effects.DurationWhileSourceRemains(ctx, ctx.Source())
				}),
		}},
	})
}
