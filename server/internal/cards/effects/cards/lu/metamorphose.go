package cardslu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Metamorphose — Instant {1}{U} (Secret Lair Drop):
//
//	"Put target permanent an opponent controls on top of its owner's library. That
//	 opponent may put an artifact, creature, enchantment, or land card from their
//	 hand onto the battlefield."
//
// Divine Gambit's two sentences with a tuck in place of the exile. "That opponent"
// is the target's controller as the spell resolves, read before the tuck; the
// permanent goes on top of its OWNER's library (a token ceases to exist), and the put
// runs from the tuck's continuation, whether or not the permanent reached the library
// (the second sentence is not an "if you do"). It is that player's own "may": any
// artifact, creature, enchantment or land card from their hand, or none, entering
// under their control.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "77d6c141-5670-4120-9346-dc2fdcb66e50",
		Name:         "Metamorphose",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.TargetPermanent("target permanent an opponent controls", effects.OpponentControls()),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			player, ok := effects.ControllerOfTarget(ctx, id)
			if !ok {
				return nil
			}
			return ctx.Game.TuckCardsToLibraryKeyedForEffect([]uuid.UUID{id}, game.TuckOptions{},
				effects.WithCarry(ctx.ItemTail(metamorphoseTucked), player))
		},
	})
}

// metamorphoseTucked is the second sentence: that opponent may put an artifact,
// creature, enchantment, or land card from their hand onto the battlefield. An
// on-disk key.
var metamorphoseTucked = effects.CardTail("metamorphose/after-tuck", func(ctx *effects.Context, o game.TailOutcome) error {
	return effects.PutFromHandOntoBattlefield{
		Player:   effects.TailCarry0(o),
		Match:    effects.Or(effects.Artifact(), effects.Creature(), effects.Enchantment(), effects.Land()),
		Optional: true,
		Label:    "Metamorphose — you may put an artifact, creature, enchantment, or land card from your hand onto the battlefield",
	}.Apply(ctx)
})
