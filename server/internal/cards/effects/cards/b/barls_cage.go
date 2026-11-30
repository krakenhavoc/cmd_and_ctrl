package cardsb

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Barl's Cage — Artifact {4} (The Dark, S82 OLD b858, #5638):
//
//	"{3}: Target creature doesn't untap during its controller's next untap step."
//
// Ajani Vengeant's hold: it skips the creature's controller's next untap step (CR 502.3), whoever
// activates it; it does nothing to a creature that is already untapped, which just stays able to tap.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "eb260cd3-9060-4a5e-bc60-a8ca13d542cc",
		Name:         "Barl's Cage",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}: Target creature doesn't untap during its controller's next untap step.",
			Purpose: game.Purpose{Answers: game.AnswerRestrict},
			Cost:    effects.ManaCost("{3}"),
			Targets: effects.TargetCreature("target creature"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id, ok := effects.B16FirstLegalTargetCard(ctx)
				if !ok {
					return nil
				}
				return effects.DoesntUntapNextUntapStep{Targets: []uuid.UUID{id}, Label: "Barl's Cage — doesn't untap during its controller's next untap step"}.Apply(ctx)
			},
		}},
	})
}
