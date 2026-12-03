package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Halana, Covering Fire — Legendary Creature — Human Archer {2}{G}, 1/2
// (Unknown Event playtest, gap7 f046, #6479):
//
//	"Partner with Alena, Frontline Rush
//	 Reach
//	 At the beginning of combat on your turn, put X +1/+1 counters on
//	 another target creature you control, where X is Halana's power."
//
// X is Halana's power as the trigger resolves, from last-known information
// when she has left (CR 608.2h); a target that is gone gets nothing
// (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "efd394cc-d6bd-42f1-90db-56edd3a4c838",
		Name:            "Halana, Covering Fire",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"reach", "partner with"},
		Triggered: []game.TriggeredAbility{
			effects.PartnerWith("Halana, Covering Fire", "Alena, Frontline Rush"),
			effects.Targeting(
				effects.AtBeginningOfYourCombat("Halana, Covering Fire — put X +1/+1 counters on another target creature you control, where X is Halana's power",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						target, ok := effects.B16FirstLegalTargetCard(ctx)
						if !ok {
							return nil
						}
						x := 0
						if c, ok := g.LookupCardForEffect(item.SourceCardID); ok && effects.OnBattlefield(g, item.SourceCardID) {
							x = c.CurrentPower()
						} else if info, ok := g.LastKnownPermanentForEffect(item.SourceCardID); ok {
							x = info.Power
						}
						if x <= 0 {
							return nil
						}
						return g.AddCounterForEffect(target, game.CounterPlusOne, x)
					}),
				effects.Another(effects.TargetCreature("another target creature you control", effects.YouControl()))),
		},
	})
}
