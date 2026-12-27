package cardsex

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Feed the Bog — Sorcery {1}{B} (Alchemy: Strixhaven,
// S82 GAP7 f131, #6479):
//
//	"Replicate {1}{B}
//	 Creature cards in your graveyard perpetually get +1/+1. Then return
//	 target creature card with mana value 3 or less from your graveyard to
//	 the battlefield."
//
// Replicate is Pyromatics' pair; each copy has its own target and runs the
// whole text. The creature cards in the graveyard as the spell resolves
// each perpetually get +1/+1 (S7-04), the target among them if it is still
// there, and then the target, if it is still a legal target (CR 608.2b),
// returns, already bigger.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:      "a7a50b0a-94d5-4e51-bbc7-d8b5a22a65fc",
		Name:          "Feed the Bog",
		Completeness:  effects.CompletenessFull,
		Targets:       effects.TargetCardInGraveyard("target creature card with mana value 3 or less from your graveyard", effects.Creature(), effects.YouOwn(), effects.ManaValueLE(3)),
		OptionalCosts: []game.AdditionalCost{effects.ReplicateMana("{1}{B}", 20)},
		Triggered:     []game.TriggeredAbility{effects.Replicate()},
		Purpose:       effects.ForTargets(effects.Reanimates(0)),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			var ids []uuid.UUID
			if p := ctx.Game.PlayerByIDForEffect(ctx.Controller()); p != nil && p.Graveyard != nil {
				for _, c := range p.Graveyard.Cards {
					if c.IsCreature() {
						ids = append(ids, c.InstanceID)
					}
				}
			}
			for _, id := range ids {
				if err := effects.PerpetuallyModifyCard(ctx, id, game.ModifyPTMod(1, 1)); err != nil {
					return err
				}
			}
			return effects.ReturnFirstLegalGraveyardTargetToBattlefield(ctx.Game, item)
		},
	})
}
