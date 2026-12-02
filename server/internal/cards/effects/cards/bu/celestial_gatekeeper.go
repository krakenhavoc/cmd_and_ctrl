package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Celestial Gatekeeper — Creature — Bird Cleric {3}{W}{W}, 2/2 (Legions, S82 gap
// batch d031, #5609):
//
//	"Flying
//	 When this creature dies, exile it, then return up to two target Bird and/or
//	 Cleric permanent cards from your graveyard to the battlefield."
//
// Reveillark's return of up to two graveyard targets, chosen as the trigger goes
// on the stack, with the Gatekeeper exiling itself first (it is exiled only if it
// is still the card that died, CR 400.7). The Gatekeeper is itself a Bird Cleric
// and in the graveyard when the targets are chosen, so it may be one of them: it
// is exiled before the return, the target is then illegal and nothing returns for
// it (CR 608.2b). The cards enter together (CR 603.6a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "a7726d8c-7539-43bc-9614-418fa12c0912",
		Name:            "Celestial Gatekeeper",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisDies("Celestial Gatekeeper — exile it, then return up to two target Bird and/or Cleric permanent cards from your graveyard to the battlefield",
					func(g *game.Game, item *game.StackItem) error {
						if err := effects.OldB882ExileThisWhenItDies(g, item); err != nil {
							return err
						}
						return effects.B24ReturnGraveyardTargetsToBattlefield(effects.NewContext(g, item), 2)
					}),
				effects.TargetCardInGraveyard("up to two target Bird and/or Cleric permanent cards from your graveyard",
					effects.YouOwn(), effects.Permanent(), effects.Or(effects.HasSubtype("Bird"), effects.HasSubtype("Cleric"))).WithCount(0, 2)),
		},
	})
}
