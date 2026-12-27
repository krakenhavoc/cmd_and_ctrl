package cardsgr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gruesome Discovery — Sorcery {2}{B}{B}:
//
//	"Target player discards two cards.
//	 Morbid — If a creature died this turn, instead that player reveals
//	 their hand, you choose two cards from it, then that player
//	 discards those cards."
//
// Morbid is read as the spell resolves, off the same turn tally
// Deathreap Ritual reads (every creature that went to a graveyard from
// the battlefield this turn, tokens included). Without it the player
// chooses their own two cards (CR 701.9b). With it the hand is revealed
// to the table and the caster chooses two cards of any kind through the
// revealed-hand pick (ADR 0116); a hand of one card gives up that one.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ecdae60b-c594-4e70-909b-83483104a42c",
		Name:         "Gruesome Discovery",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target player"),
		Purpose:      effects.ForTargets(game.TargetPurpose{Slot: 0, Discards: 2}),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			player := effects.TargetedPlayer(ctx)
			if player == uuid.Nil {
				return nil
			}
			if effects.B11CreaturesDiedThisTurn(ctx.Game) > 0 {
				return effects.ChooseFromRevealedHand{Player: player, Count: 2}.Apply(ctx)
			}
			ctx.Game.QueueDiscardChoiceForEffect(game.DiscardPrompt{
				Player: player,
				Source: item.SourceCardID,
				N:      2,
			})
			return nil
		},
	})
}
