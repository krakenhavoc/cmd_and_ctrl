package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Fold into Aether — Instant {2}{U}{U} (Fifth Dawn, #5604):
//
//	"Counter target spell. If that spell is countered this way, its
//	 controller may put a creature card from their hand onto the
//	 battlefield."
//
// The spell's controller is read before the counter. Only a spell that
// really left the stack was "countered this way": one that can't be
// countered stays and gives nothing. The offer is that player's own,
// optional, over the creature cards in their hand.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bc2f807b-555d-4a62-ab14-75fe62c64b97",
		Name:         "Fold into Aether",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove, Targets: game.ForTargets(effects.CountersTarget(0))},
		Targets:      effects.TargetSpell("target spell"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			legal := ctx.LegalTargets()
			if len(legal) == 0 || legal[0].Kind != game.TargetCard {
				return nil
			}
			id := legal[0].ID
			spell := ctx.Game.StackItemForEffect(id)
			if spell == nil {
				return nil
			}
			owner := spell.Controller
			if err := (effects.CounterTarget{StackID: id}).Apply(ctx); err != nil {
				return err
			}
			if ctx.Game.StackItemForEffect(id) != nil || ctx.Game.PlayerByIDForEffect(owner) == nil {
				return nil
			}
			return effects.PutFromHandOntoBattlefield{
				Player:   owner,
				Match:    effects.Creature(),
				Optional: true,
				Label:    "Fold into Aether — you may put a creature card from your hand onto the battlefield",
			}.Apply(ctx)
		},
	})
}
