package cardsv

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Vona de Iedo, the Antifex — Legendary Creature — Vampire Cleric Knight
// {2}{W}{B}{B}, 4/2 (Alchemy: Outlaws of Thunder Junction; S82 GAP8 batch
// g062, seam S8-34, #6479):
//
//	"Menace
//	 When Vona de Iedo enters, destroy target nonland, nontoken permanent an
//	 opponent controls. Then you may discard a card. If you do, conjure a
//	 duplicate of that permanent into your hand, and the duplicate
//	 perpetually gains prismatic."
//
// The destruction happens first; "Then you may discard a card" is asked
// whether or not it was destroyed (an indestructible permanent survives
// and is still "that permanent"). A discard conjures a duplicate (S7-13)
// of the permanent's card with prismatic (S8-34). A target that is
// illegal as the trigger resolves stops the whole ability (CR 608.2b).
func init() {
	effects.Register(effects.Spec{
		OracleID:        "e78062d2-5e06-40d0-b44e-cb6a7994cc41",
		Name:            "Vona de Iedo, the Antifex",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"menace"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisEnters("Vona de Iedo — destroy target nonland, nontoken permanent an opponent controls; you may discard a card to conjure a duplicate of it",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						id := effects.FirstLegalBattlefieldTarget(ctx)
						if id == uuid.Nil {
							return nil
						}
						if err := (effects.DestroyTarget{Target: id}).Apply(ctx); err != nil {
							return err
						}
						return effects.MayDiscardToDuplicateWithPrismatic(ctx, id,
							"Vona de Iedo — you may discard a card. If you do, conjure a duplicate of that permanent into your hand")
					}),
				effects.TargetPermanent("target nonland, nontoken permanent an opponent controls",
					effects.Nonland(), effects.Not(effects.IsTokenPredicate()), effects.OpponentControls()),
			),
		},
	})
}
