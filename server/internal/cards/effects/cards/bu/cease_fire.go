package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cease-Fire — Instant {2}{W} (Odyssey, S82 gap batch d011, #5613):
//
//	"Target player can't cast creature spells this turn.
//	 Draw a card."
//
// The ban lasts until end of turn (as Moonhold's); the controller draws whether or
// not the target is still legal, as long as the spell resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9e48eb8e-ec62-4d73-ac80-31e6fe74ec31",
		Name:         "Cease-Fire",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target player"),
		Purpose:      game.Purpose{Draws: 1, Answers: game.AnswerRestrict, CastBan: true},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			for _, t := range ctx.LegalTargets() {
				if t.Kind != game.TargetPlayer {
					continue
				}
				if err := (effects.RestrictCasting{
					Player:   t.ID,
					Rule:     game.CastBanRule{Kind: game.CastBanOutright, Filter: game.PermissionFilter{CreatureOnly: true}},
					Label:    "Cease-Fire — can't cast creature spells this turn",
					Duration: effects.DurationUntilEndOfTurn(ctx),
				}).Apply(ctx); err != nil {
					return err
				}
			}
			return effects.DrawCards{N: 1}.Apply(ctx)
		},
	})
}
