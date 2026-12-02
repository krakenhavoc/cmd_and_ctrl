package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Microscope — Artifact {2} (Mystery Booster 2 playtest):
//
//	"{T}: Surveil 1.
//	 {T}: Target permanent card in a graveyard becomes a 0/0 black Germ
//	 creature in addition to its other colors and types until end of turn.
//	 (This effect ends if it leaves the graveyard.)"
//
// The second ability's effect is game.GraveyardCardBecomesForEffect
// (graveyard_becomes.go): a record naming the card as the object it is,
// applied by the zone layer step in layers 4, 5 and 7b, so for the rest
// of the turn the card is a creature card, black and 0/0 to everything
// that reads a graveyard card's types, colours or size (a "creature card
// in a graveyard" target, a count of creature cards). It ends at cleanup
// or when the card leaves the graveyard (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8dde3f91-ebc8-4de6-9261-88010e1a7c73",
		Name:         "Microscope",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{T}: Surveil 1.",
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Cost:    game.AbilityCost{Tap: true},
				Effect:  effects.Do(effects.Surveil{N: 1}),
			},
			{
				Label:   "{T}: Target permanent card in a graveyard becomes a 0/0 black Germ creature in addition to its other colors and types until end of turn.",
				Cost:    game.AbilityCost{Tap: true},
				Targets: effects.TargetCardInGraveyard("target permanent card in a graveyard", effects.Permanent()),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, t := range ctx.LegalTargets() {
						g.GraveyardCardBecomesForEffect(ctx.Source(), t.ID, game.GraveyardBecomesRecord{
							AddTypes:    []string{"Creature"},
							AddSubtypes: []string{"Germ"},
							AddColors:   []string{"B"},
							SetPT:       true,
						})
					}
					return nil
				},
			},
		},
	})
}
