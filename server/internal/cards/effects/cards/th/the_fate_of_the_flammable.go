package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Fate of the Flammable — Scheme (Archenemy: Nicol Bolas, GAP7 batch
// f221, seam S7-19, #6479):
//
//	"When you set this scheme in motion, target opponent chooses self or
//	 others. If that player chooses self, this scheme deals 6 damage to that
//	 player. If the player chooses others, this scheme deals 3 damage to each
//	 of your other opponents."
//
// The targeted opponent answers as the ability resolves; the scheme is the
// damage's source (CR 314.7). With the target gone the ability does nothing
// (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7d85ea1a-04ac-4b24-a1d4-d8fdb6cfd0dd",
		Name:         "The Fate of the Flammable",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.TriggerDamagingUntargetedPlayer(effects.Targeting(effects.WhenYouSetThisSchemeInMotion("The Fate of the Flammable — target opponent chooses self or others",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					opp := effects.OpponentTarget(ctx)
					if opp == uuid.Nil {
						return nil
					}
					return effects.F221AskSelfOrOthers(ctx, opp, "The Fate of the Flammable — choose self (6 damage to you) or others (3 damage to each of the archenemy's other opponents)", theFateOfTheFlammableAnswered)
				}),
				effects.TargetPlayer("target opponent", effects.Opponent()))),
		},
	})
}

// theFateOfTheFlammableAnswered is the damage. An on-disk key: never renamed,
// never reused.
var theFateOfTheFlammableAnswered = effects.OptionPickThen("option-pick/the-fate-of-the-flammable-answer", func(ctx *effects.Context, r game.OptionPicked) error {
	self, ok := effects.F221ChoseSelf(r)
	if !ok {
		return nil
	}
	if self {
		return effects.DealDamage{Source: ctx.Source(), Target: r.Chooser, Amount: 6}.Apply(ctx)
	}
	for _, opp := range effects.F221OtherOpponents(ctx, r.Chooser) {
		if err := (effects.DealDamage{Source: ctx.Source(), Target: opp, Amount: 3}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
})
