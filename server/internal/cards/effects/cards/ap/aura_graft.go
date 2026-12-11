package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Aura Graft — Instant {1}{U} (Odyssey, S82 gap batch d010, #5613):
//
//	"Gain control of target Aura that's attached to a permanent. Attach it to
//	 another permanent it can enchant."
//
// The target is an Aura on the battlefield attached to a permanent (Simic
// Guildmage's clause). Control is gained first, with no duration (CR 611.2a),
// then its new controller chooses the permanent it moves to, from the
// permanents other than its current host that it can enchant (OldD010AuraGraft).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "00317e4f-0228-469a-9789-fb6c39976860",
		Name:         "Aura Graft",
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Completeness: effects.CompletenessFull,
		Targets:      effects.BattlefieldSpec("permanent", "target Aura that's attached to a permanent", effects.OldD010AuraAttachedToAPermanent),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.OldD010AuraGraft(ctx.Game, item)
		},
	})
}
