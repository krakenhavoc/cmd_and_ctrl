package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Optimus Prime, Inspiring Leader — Legendary Artifact Creature —
// Autobot {3}{R}{W}, 4/5 (Transformers promo, S82 #6479):
//
//	"{1}: Turn target permanent you control to its other face.
//	 {1}: Until end of turn, Optimus Prime, Inspiring Leader becomes a
//	 Construct with base power and toughness 6/6 and creatures you control
//	 gain trample."
//
// "Turn to its other face" is the verb a double-faced permanent's two
// faces share: it transforms (or converts) the permanent in place
// (CR 701.27a, 701.28a). A permanent with no other face does nothing
// (CR 701.27c). The second ability is one resolution: the Prime becomes a
// Construct (CR 205.1a: its Autobot type is replaced) with base 6/6 and
// then every creature you control as it resolves, the Prime included,
// gains trample (CR 611.2c). An ability that resolves after the Prime
// became a new object does nothing to it (CR 400.7).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9cf22aee-0f97-4bf6-8941-22c7e0dcafd7",
		Name:         "Optimus Prime, Inspiring Leader",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{1}: Turn target permanent you control to its other face.",
				Cost:    effects.ManaCost("{1}"),
				Targets: effects.TargetPermanent("target permanent you control", effects.YouControl()),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, t := range ctx.LegalTargets() {
						if t.Kind == game.TargetCard {
							return effects.Transform{Target: t.ID}.Apply(ctx)
						}
					}
					return nil
				},
			},
			{
				Label:   "{1}: Until end of turn, Optimus Prime, Inspiring Leader becomes a Construct with base power and toughness 6/6 and creatures you control gain trample.",
				Cost:    effects.ManaCost("{1}"),
				Purpose: game.Purpose{Answers: game.AnswerAnimate | game.AnswerPump | game.AnswerCombatGrant},
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if !effects.SourceIsNewObject(g, item) {
						mods := append([]game.Mod{game.SetCreatureTypesMod(ctx.TextSubtype("Construct"))}, game.SetBasePTMods(6, 6)...)
						if err := effects.UntilEndOfTurn(ctx, item.SourceCardID, nil, "Optimus Prime — a 6/6 Construct", mods...); err != nil {
							return err
						}
					}
					return effects.GrantKeywordUntilEOT{
						Match:    effects.And(effects.Creature(), effects.YouControl()),
						Keywords: []string{"trample"},
						Label:    "Optimus Prime — trample",
					}.Apply(ctx)
				},
			},
		},
	})
}
