package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sundering Sentinel — Artifact Creature — Construct {2}{R}{R}{W}{W}, 6/7
// (Alchemy: Secrets of Strixhaven; S82 GAP7 batch f189, #6479):
//
//	"Starting intensity 2
//	 When this creature enters, it deals X damage to any target and you
//	 gain X life, where X is this creature's intensity. Then it
//	 intensifies.
//	 At the beginning of your end step, exile this creature. At the
//	 beginning of your next upkeep, return it to the battlefield under its
//	 owner's control. It gains haste."
//
// Intensity is seam S7-14 (game/intensity.go). X is read as the trigger
// resolves; "it intensifies" is by 1, and only while it is still the
// permanent that entered (CR 400.7). The end-step exile is mandatory and
// only for the same Sentinel; it returns at the beginning of your next
// upkeep with haste, keeping its intensity, which is the card's, so each
// return deals and gains one more.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:          "93d28a2f-b559-47a6-8e89-cc09e50e54bf",
		Name:              "Sundering Sentinel",
		Completeness:      effects.CompletenessFull,
		StartingIntensity: effects.Intensity(2),
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters("Sundering Sentinel — it deals X damage to any target and you gain X life, X its intensity; then it intensifies",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					x := effects.SourceIntensity(ctx)
					if t, ok := effects.FirstLegalTarget(ctx); ok {
						if err := (effects.DealDamage{Source: item.SourceCardID, Target: t.ID, Amount: x}).Apply(ctx); err != nil {
							return err
						}
						if err := (effects.GainLife{Player: item.Controller, Amount: x}).Apply(ctx); err != nil {
							return err
						}
					}
					return effects.IntensifySelf{N: 1}.Apply(ctx)
				}), effects.TargetAny()),
			effects.AtYourEndStep("Sundering Sentinel — exile it; return it at the beginning of your next upkeep with haste",
				effects.F188ExileUntilYourNextUpkeep),
		},
	})
}
