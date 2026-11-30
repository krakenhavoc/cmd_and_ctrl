package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Jade Statue — Artifact {4} (Limited Edition Alpha, S82 OLD b899, #5642):
//
//	"{2}: This artifact becomes a 3/6 Golem artifact creature until end of
//	 combat. Activate only during combat."
//
// The animation lasts to the end of the combat phase it was made in
// (DurationUntilEndOfCombat), setting 3/6 at layer 7b and adding the Golem
// creature type; it is activated only during a combat phase.
//
// No simplification.
func init() {
	const label = "Jade Statue — becomes a 3/6 Golem artifact creature until end of combat"
	effects.Register(effects.Spec{
		OracleID:     "96162b22-41e7-4559-aa1b-c18f42abcb52",
		Name:         "Jade Statue",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:     "{2}: This artifact becomes a 3/6 Golem artifact creature until end of combat. Activate only during combat.",
			Purpose:   game.Purpose{Answers: game.AnswerValue},
			Cost:      effects.ManaCost("{2}"),
			Condition: effects.OldB823DuringCombat(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				d, ok := effects.DurationUntilEndOfCombat(ctx)
				if !ok {
					return nil
				}
				return effects.BecomeCreatureUntilEOT{
					Types: []string{"Artifact", "Creature"}, Subtypes: []string{"Golem"},
					SetPower: 3, SetToughness: 6, Label: label,
				}.ApplyFor(ctx, d)
			},
		}},
	})
}
