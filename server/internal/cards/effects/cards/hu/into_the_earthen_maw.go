package cardshu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Into the Earthen Maw — Scheme (Archenemy: Nicol Bolas, GAP7 batch f219, seam
// S7-19, #6479):
//
//	"When you set this scheme in motion, exile up to one target creature with
//	 flying, up to one target creature without flying, and all cards from up to
//	 one target opponent's graveyard."
//
// Three independent "up to one" target clauses (CR 601.2c) chosen as the ability
// goes on the stack and re-checked as it resolves (CR 608.2b): a creature with
// flying, a creature without flying (read through the layered view), and an
// opponent whose whole graveyard is exiled. A missing or illegal clause does
// nothing and the others still happen.
//
// No simplification.
func init() {
	const name = "Into the Earthen Maw"
	trigger := effects.WhenYouSetThisSchemeInMotion(name+" — exile up to one target creature with flying, up to one target creature without flying, and all cards from up to one target opponent's graveyard",
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			var creatures []uuid.UUID
			for i := range 2 {
				if t, ok := ctx.ClauseTarget(i); ok && t.Kind == game.TargetCard {
					creatures = append(creatures, t.ID)
				}
			}
			var owner uuid.UUID
			if t, ok := ctx.ClauseTarget(2); ok && t.Kind == game.TargetPlayer {
				owner = t.ID
			}
			// The two creatures are exiled together, then the graveyard.
			if len(creatures) > 0 {
				if err := g.ExileCardsKeyedForEffect(creatures, game.KeyedTail{}); err != nil {
					return err
				}
			}
			if owner == uuid.Nil {
				return nil
			}
			return effects.ExileGraveyardForEffect(g, item, owner)
		})
	trigger.Targets = effects.Clauses(
		effects.TargetCreature("up to one target creature with flying", effects.HasKeyword("flying")).WithCount(0, 1),
		effects.TargetCreature("up to one target creature without flying", effects.WithoutKeyword("flying")).WithCount(0, 1),
		effects.TargetPlayer("up to one target opponent", effects.Opponent()).WithCount(0, 1),
	)
	effects.Register(effects.Spec{
		OracleID:     "ca277e81-0caa-44cd-a86c-080b3b9b96cc",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Triggered:    []game.TriggeredAbility{trigger},
	})
}
