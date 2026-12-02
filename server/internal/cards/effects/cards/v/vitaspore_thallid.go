package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Vitaspore Thallid — Creature — Fungus {1}{G}, 1/1 (Planar Chaos, S82, #5595):
//
//	"At the beginning of your upkeep, put a spore counter on this creature.
//	 Remove three spore counters from this creature: Create a 1/1 green
//	 Saproling creature token.
//	 Sacrifice a Saproling: Target creature gains haste until end of turn."
//
// The first two lines are the Thallid family's shared rows
// (S82OldB853SporeUpkeep, S82OldB853SaprolingRow); the third is a sacrifice
// cost on a Saproling you control (Nemata's cost) with a
// target creature gaining haste until end of turn.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8940f80b-9c8d-48c0-97c0-c18d77797911",
		Name:         "Vitaspore Thallid",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{effects.S82OldB853SporeUpkeep("Vitaspore Thallid")},
		Activated: []effects.ActivatedAbility{
			effects.S82OldB853SaprolingRow(),
			{
				Label: "Sacrifice a Saproling: Target creature gains haste until end of turn.",
				Purpose: effects.WithAnswers(effects.ForTargets(game.TargetPurpose{
					Slot: 0, UntilEndOfTurn: game.TargetBenefit, Pump: &game.Pump{Keywords: []string{"haste"}},
				}), game.AnswerCombatGrant|game.AnswerSacOutlet),
				Cost:    effects.SacrificeN(1, "a Saproling", effects.HasSubtype("Saproling")),
				Targets: effects.TargetCreature("target creature"),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, t := range ctx.LegalTargets() {
						if t.Kind != game.TargetCard {
							continue
						}
						return effects.GrantKeywordUntilEOT{Target: t.ID, Keywords: []string{"haste"},
							Label: "Vitaspore Thallid — haste until end of turn"}.Apply(ctx)
					}
					return nil
				},
			},
		},
	})
}
