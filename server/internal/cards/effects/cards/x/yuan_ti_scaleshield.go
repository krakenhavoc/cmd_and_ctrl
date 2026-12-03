package cardsx

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Yuan-Ti Scaleshield — Instant {2}{G} (Alchemy: Baldur's Gate, S82 GAP7
// batch f105, #6479):
//
//	"Permanents you control gain hexproof and indestructible until end of
//	 turn.
//	 Seek a creature card if an opponent has cast a spell with mana value 3
//	 or less this turn."
//
// The grant is Heroic Intervention's: the permanents you control as the spell
// resolves (CR 611.2c). The seek (seek.go, seam S7-03) happens when any
// opponent cast a spell this turn whose mana value, as it became cast, was 3
// or less; this spell does not count for an opponent that did not cast it
// (OpponentCastSpellWithManaValueAtMostThisTurnForEffect).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "95b337ae-e15c-457d-bcc2-0c738cb94b1e",
		Name:         "Yuan-Ti Scaleshield",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerProtect | game.AnswerSurvive, Tutors: 1},
		OnResolve: effects.ResolveSteps(
			effects.GrantKeywordUntilEOT{
				Match:    effects.YouControl(),
				Keywords: []string{"hexproof", "indestructible"},
				Label:    "Yuan-Ti Scaleshield — hexproof and indestructible",
			},
			effects.Instruction(func(ctx *effects.Context) error {
				if !ctx.Game.OpponentCastSpellWithManaValueAtMostThisTurnForEffect(ctx.Controller(), 3) {
					return nil
				}
				return effects.Seek{N: 1, Match: func(c game.Card) bool { return c.IsCreature() }}.Apply(ctx)
			}),
		),
	})
}
