package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Territorial Strike — Sorcery {1}{B}{G} (Alchemy: Tarkir Dragonstorm, S82
// GAP7 f132, #6479):
//
//	"As an additional cost to cast this spell, you may behold a Dragon
//	 creature.
//	 Destroy target nonland permanent. If a Dragon creature was beheld, it
//	 perpetually gets +2/+2."
//
// The behold is Hulk's Thunderclap's optional cost (a Dragon you control or a
// Dragon card revealed from hand, CR 701.4a); the announcement records the
// card named (PaidCost.Beheld), and "it" is that card wherever it is now:
// it perpetually gets +2/+2 (S7-04) after the destruction, so a Dragon that
// is the target and was destroyed still gets the change in the graveyard.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:      "ea48640e-a135-4d06-9a24-f8c4a6dab78d",
		Name:          "Territorial Strike",
		Completeness:  effects.CompletenessFull,
		Targets:       effects.TargetPermanent("target nonland permanent", effects.Nonland()),
		OptionalCosts: []game.AdditionalCost{effects.OptionalBehold("a", "Dragon")},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if err := effects.DestroyFirstLegalTarget(ctx.Game, item); err != nil {
				return err
			}
			for _, id := range ctx.BeheldCards() {
				if err := effects.PerpetuallyModifyCard(ctx, id, game.ModifyPTMod(2, 2)); err != nil {
					return err
				}
			}
			return nil
		},
	})
}
