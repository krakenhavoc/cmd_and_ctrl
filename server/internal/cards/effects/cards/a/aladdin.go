package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Aladdin — Creature — Human Rogue {2}{R}{R}, 1/1 (Arabian Nights, S82 OLD batch 893, #5641):
//
//	"{1}{R}{R}, {T}: Gain control of target artifact for as long as you control this creature."
//
// Thrull Champion's duration: the control effect ends the moment the activator stops controlling
// Aladdin (CR 611.2b), including if Aladdin leaves the battlefield.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9a410f83-ed92-4b55-834a-c7cec8f5d1e2",
		Name:         "Aladdin",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{R}{R}, {T}: Gain control of target artifact for as long as you control this creature.",
			Purpose: game.Purpose{Answers: game.AnswerRemove},
			Cost:    effects.Plus(effects.ManaCost("{1}{R}{R}"), effects.TapCost()),
			Targets: effects.TargetPermanent("target artifact", effects.Artifact()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				for _, t := range ctx.LegalTargets() {
					if t.Kind != game.TargetCard {
						continue
					}
					d, ok := effects.DurationWhileYouControlSource(ctx, item.SourceCardID, item.Controller)
					if !ok {
						return nil
					}
					return effects.GainControl{
						Target:     t.ID,
						Controller: item.Controller,
						Duration:   d,
						Label:      "Aladdin — control for as long as you control Aladdin",
					}.Apply(ctx)
				}
				return nil
			},
		}},
	})
}
