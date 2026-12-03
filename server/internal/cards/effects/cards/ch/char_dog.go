package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Char-Dog — Artifact Creature — Dog Food {2}{R}, 1/1 (Unknown Event, S82
// gap7 f053, #6479):
//
//	"Protection from red
//	 When this creature enters, it deals 4 damage to any target and 2
//	 damage to you.
//	 {G}, {T}, Sacrifice this creature: You gain 3 life."
//
// The two hits are one object dealing them at once (one damage instance).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "660ef596-8a2d-4c66-a9d5-264401980244",
		Name:            "Char-Dog",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"protection from red"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters("Char-Dog — 4 damage to any target and 2 damage to you",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					ref, ok := ctx.SourceRef()
					if !ok || len(item.Targets) == 0 {
						return nil
					}
					return g.DamageInstanceForEffect(func() error {
						if err := (effects.DealDamage{SourceObject: &ref, Target: item.Targets[0].ID, Amount: 4}).Apply(ctx); err != nil {
							return err
						}
						return effects.DealDamage{SourceObject: &ref, Target: item.Controller, Amount: 2}.Apply(ctx)
					})
				}), effects.TargetAny()),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{G}, {T}, Sacrifice this creature: You gain 3 life.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    game.AbilityCost{Mana: "{G}", Tap: true, SacrificeSelf: true},
			Effect:  effects.Do(effects.GainLife{Amount: 3}),
		}},
	})
}
