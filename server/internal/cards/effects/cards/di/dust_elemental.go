package cardsdi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dust Elemental — Creature — Elemental {2}{W}{W}, 6/6 (Planar Chaos, #5595,
// S82 gap batch d082):
//
//	"Flash
//	 Flying; fear
//	 When this creature enters, return three creatures you control to their
//	 owner's hand."
//
// The return is Roaring Primadox's pick over the creatures you control (this
// one included), asked for exactly three, or for all of them when you control
// fewer (CR 609.3).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "4d08e822-6535-44b7-a100-e5e1e8f5c3e3",
		Name:            "Dust Elemental",
		Purpose:         game.Purpose{Answers: game.AnswerSurvive | game.AnswerMakesBlocker},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash", "flying", "fear"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Dust Elemental — return three creatures you control to their owner's hand",
				func(g *game.Game, item *game.StackItem) error {
					return effects.ChoosePermanents{
						Question: "Dust Elemental — return three creatures you control to their owner's hand",
						Candidates: func(g *game.Game, of uuid.UUID) ([]uuid.UUID, int, int) {
							var out []uuid.UUID
							for _, c := range g.BattlefieldCardsForEffect() {
								if c.Controller == of && c.IsCreature() {
									out = append(out, c.InstanceID)
								}
							}
							return out, min(3, len(out)), min(3, len(out))
						},
						Keyed: effects.BouncedChosen,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
