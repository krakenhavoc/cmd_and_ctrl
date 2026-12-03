package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Alena, Frontline Rush — Legendary Creature — Human Scout {1}{R}, 1/1
// (Unknown Event playtest, gap7 f045, #6479):
//
//	"Partner with Halana, Covering Fire
//	 First strike
//	 At the beginning of combat on your turn, another target creature you
//	 control gets +1/+0 and gains haste until end of turn."
//
// Partner with is the shared entry search; the combat trigger is
// Reckless Stormseeker's targeted shape with "another" as object
// identity (the source is excluded), re-checked as it resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "40b90402-676c-4b03-b50e-006e49ada1ec",
		Name:            "Alena, Frontline Rush",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike", "partner with"},
		Triggered: []game.TriggeredAbility{
			effects.PartnerWith("Alena, Frontline Rush", "Halana, Covering Fire"),
			effects.Targeting(
				effects.AtBeginningOfYourCombat("Alena, Frontline Rush — another target creature you control gets +1/+0 and gains haste until end of turn",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						target, ok := effects.B16FirstLegalTargetCard(ctx)
						if !ok {
							return nil
						}
						if err := (effects.BoostUntilEOT{Target: target, Power: 1, Label: "Alena, Frontline Rush — +1/+0"}).Apply(ctx); err != nil {
							return err
						}
						return effects.GrantKeywordUntilEOT{Target: target, Keywords: []string{"haste"}, Label: "Alena, Frontline Rush — haste"}.Apply(ctx)
					}),
				effects.Another(effects.TargetCreature("another target creature you control", effects.YouControl()))),
		},
	})
}
