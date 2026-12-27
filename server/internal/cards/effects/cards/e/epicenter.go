package cardse

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Epicenter — Sorcery {4}{R} (Odyssey, S82 gap batch d013, #5613):
//
//	"Target player sacrifices a land of their choice.
//	 Threshold — Each player sacrifices all lands they control instead if
//	 there are seven or more cards in your graveyard."
//
// The target is chosen as the spell is cast whether or not threshold holds. As
// it resolves, threshold (the caster's graveyard, with the spell already off
// the stack) turns the edict into every land of every player at once
// (Wave of Vitriol's simultaneous sacrifice). Otherwise Misguided Rage's
// single edict: the target player picks the land. A target that has become
// illegal makes the whole spell fizzle (CR 608.2b), the threshold half
// included.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "264cb7f6-6d36-4e58-87f4-83ccaa998a32",
		Name:         "Epicenter",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target player"),
		Purpose:      game.Purpose{Answers: game.AnswerValue, Targets: game.ForTargets(game.TargetPurpose{Slot: 0, Sacrifices: "land"})},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			player, ok := effects.FirstLegalPlayerTarget(ctx)
			if !ok {
				return nil
			}
			if effects.SpellThreshold()(ctx.Game, item) {
				var ids []uuid.UUID
				for _, c := range effects.MatchingBattlefield(ctx, effects.Land()) {
					ids = append(ids, c.InstanceID)
				}
				if len(ids) == 0 {
					return nil
				}
				return ctx.Game.SacrificeAllKeyedForEffect(ctx.Source(), ids, game.KeyedTail{})
			}
			ctx.Game.PlayerSacrificesForEffect(ctx.Source(), player, effects.SacrificeSpec("a land", effects.Land()), "Epicenter — sacrifice a land")
			return nil
		},
	})
}
