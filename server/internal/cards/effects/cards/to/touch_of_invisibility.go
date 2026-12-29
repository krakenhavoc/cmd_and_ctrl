package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Touch of Invisibility — Sorcery {3}{U} (Odyssey, #5613):
//
//	"Target creature can't be blocked this turn.
//	 Draw a card."
//
// Biolume Serpent's can't-be-blocked until end of turn on the chosen creature,
// then the controller draws. With an illegal target the whole spell does nothing
// (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "791fbaf1-43eb-4555-9275-c4b344f65942",
		Name:         "Touch of Invisibility",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		Purpose:      game.Purpose{Draws: 1, Targets: game.ForTargets(game.TargetPurpose{Slot: 0, UntilEndOfTurn: game.TargetBenefit, Pump: &game.Pump{CantBeBlocked: true}})},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			if err := (effects.RestrictUntilEOT{Target: id, Restrictions: game.CantBeBlocked, Label: "Touch of Invisibility — can't be blocked"}).Apply(ctx); err != nil {
				return err
			}
			return effects.DrawCards{Player: item.Controller, N: 1}.Apply(ctx)
		},
	})
}
