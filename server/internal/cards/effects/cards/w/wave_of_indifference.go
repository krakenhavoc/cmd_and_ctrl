package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wave of Indifference — Sorcery {X}{R} (Onslaught, #5610):
//
//	"X target creatures can't block this turn."
//
// Aether Tide's target count (the announced X) with Blinding Flare's
// "can't block this turn" on each target still legal as the spell resolves
// (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "932a47fa-9b78-4c7b-8df8-65e0309d663c",
		Name:         "Wave of Indifference",
		Completeness: effects.CompletenessFull,
		Purpose:      effects.ForTargets(effects.CantBlockUntilEOT(0, 0, 0)),
		Targets:      effects.TargetsCountedByX(effects.TargetCreature("X target creatures")),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			for _, id := range effects.S82OldB366LegalTargetCards(ctx) {
				if err := (effects.RestrictUntilEOT{Target: id, Restrictions: game.CantBlock, Label: "Wave of Indifference — can't block"}).Apply(ctx); err != nil {
					return err
				}
			}
			return nil
		},
	})
}
