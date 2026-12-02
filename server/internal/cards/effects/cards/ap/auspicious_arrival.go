package cardsap

import (
	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Auspicious Arrival — Instant {1}{W} (Murders at Karlov Manor, #4469):
//
//	"Target creature gets +2/+2 until end of turn. Investigate. (Create
//	 a Clue token. It's an artifact with "{2}, Sacrifice this token:
//	 Draw a card.")"
//
// Artful Maneuver's pump, then Deduce's Clue as the next step. A target
// that has become illegal counters the whole spell (CR 608.2b), so no
// Clue is made then.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b25d5b06-44cf-42bc-90dd-3b238f702361",
		Name:         "Auspicious Arrival",
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.BenefitUntilEOT(0, 2, 2)), game.AnswerPump),
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		OnResolve: effects.ResolveSteps(
			effects.OnTheTargetCard(func(ctx *effects.Context, id uuid.UUID) error {
				return effects.BoostUntilEOT{Target: id, Power: 2, Toughness: 2, Label: "Auspicious Arrival — +2/+2"}.Apply(ctx)
			}),
			effects.Investigate{N: 1},
		),
	})
}
