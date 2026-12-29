package cardsso

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sorrow's Path — Land (The Dark, S82 OLD b863, #5638):
//
//	"{T}: Choose two target blocking creatures controlled by the same opponent.
//	 If each of those creatures could block all creatures that the other is
//	 blocking, remove both of them from combat. Each one then blocks all
//	 creatures the other was blocking.
//	 Whenever this land becomes tapped, it deals 2 damage to you and each
//	 creature you control."
//
// The targets are two distinct blocking creatures of one opponent (Incriminate's
// "another target creature controlled by the same player", with the first
// pick an opponent's: at a team table not a teammate's, CR 102.3, #9990). The swap is the engine's (#6193,
// Game.SwapBlockersForEffect, CR 509.1h, 509.3): it checks, as the ability
// resolves, that each could block everything the other blocks, and changes
// nothing when either could not; the attackers stay blocked throughout, so none
// of them becomes blocked again. The damage is a trigger on the land becoming
// tapped (the {T} cost included, CR 701.26a), dealt at once by the land to its
// controller and each creature that player controls.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5419eae0-3c12-4748-9cf8-d927752e527e",
		Name:         "Sorrow's Path",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label: "{T}: Choose two target blocking creatures controlled by the same opponent. If each of those creatures could block all creatures that the other is blocking, remove both of them from combat. Each one then blocks all creatures the other was blocking.",
			Cost:  effects.TapCost(),
			Targets: effects.Clauses(
				effects.TargetCreature("target blocking creature controlled by an opponent", effects.BlockingCreature(), effects.OpponentControls()),
				effects.Distinct(effects.ControlledByTargetsController(effects.TargetCreature("another target blocking creature controlled by the same opponent", effects.BlockingCreature()), 0)),
			),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				var ids []uuid.UUID
				for _, t := range ctx.LegalTargets() {
					if t.Kind == game.TargetCard {
						ids = append(ids, t.ID)
					}
				}
				if len(ids) != 2 {
					return nil
				}
				g.SwapBlockersForEffect(ids[0], ids[1])
				return nil
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventTapCard, effects.ThisBecameTapped, "Sorrow's Path — it deals 2 damage to you and each creature you control",
				effects.S82OldB863DamageYouAndYourCreatures(2)),
		},
	})
}
