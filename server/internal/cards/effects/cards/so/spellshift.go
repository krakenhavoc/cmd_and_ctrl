package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Spellshift — Instant {3}{U} (Planar Chaos, #5595, S82 gap batch d084):
//
//	"Counter target instant or sorcery spell. Its controller reveals cards from
//	 the top of their library until they reveal an instant or sorcery card. That
//	 player may cast that card without paying its mana cost. Then the player
//	 shuffles."
//
// Quash's counter, which reads the spell's controller before it goes. That player
// reveals until an instant or sorcery card, may cast it free during this
// resolution (CR 608.2g, Treasure Keeper's offer) and shuffles; with nothing to
// reveal or cast they still shuffle. A spell that is no longer a legal target
// makes the whole spell do nothing (CR 608.2b), so nothing is revealed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "640fc475-5708-4ee6-a1a9-8f0722e22b48",
		Name:         "Spellshift",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove}, // a counterspell (#4734)
		Targets:      effects.TargetSpell("target instant or sorcery spell", effects.Or(effects.Instant(), effects.Sorcery())),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			target, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			spell := ctx.Game.StackItemForEffect(target)
			if spell == nil {
				return nil
			}
			victim := spell.Controller
			if err := (effects.CounterTarget{StackID: target}).Apply(ctx); err != nil {
				return err
			}
			return effects.RevealUntilInstantOrSorceryMayCastFreeThenShuffle(ctx, victim, "Spellshift")
		},
	})
}
