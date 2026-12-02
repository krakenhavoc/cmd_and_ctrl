package cardsb

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Balloon Stand — Artifact — Attraction (Unfinity, S82 #6479):
//
//	"Visit — Choose one.
//	 • Create a 1/1 red Balloon creature token with flying.
//	 • Sacrifice a Balloon. If you do, target creature gains flying until end of
//	   turn."
//
// A modal visit (Aether Channeler's shape: the modes ride the trigger). The
// second bullet's target is chosen as the ability is put on the stack (CR
// 601.2c, 603.3d); the sacrifice is made as it resolves and "if you do" runs
// for the Balloon that really left (the keyed sacrifice's tail).
//
// No simplification.
func init() {
	visit := effects.Visit("Balloon Stand", func(*game.Game, *game.StackItem) error { return nil })
	visit.Modes = effects.ChooseOne(
		effects.ModeDoing("Create a 1/1 red Balloon creature token with flying.", nil, func(item *game.StackItem, ctx *effects.Context, _ int) error {
			return effects.CreateToken{Controller: item.Controller, Template: effects.TokenCard("1/1 red Balloon with flying"), N: 1}.Apply(ctx)
		}),
		effects.ModeDoing("Sacrifice a Balloon. If you do, target creature gains flying until end of turn.",
			effects.TargetCreature("target creature"),
			func(item *game.StackItem, ctx *effects.Context, _ int) error {
				return effects.MustSacrificeOne(ctx.Game, item, "Balloon Stand — sacrifice a Balloon",
					effects.And(effects.YouControl(), effects.HasSubtype("Balloon")), balloonStandSacrificed)
			}),
	)
	effects.Register(effects.Spec{
		OracleID:     "abb6f51b-2a14-44ac-8c19-e135c9deb1ea",
		Name:         "Balloon Stand",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{visit},
	})
}

// balloonStandSacrificed is "if you do": the target gains flying until end of
// turn. An on-disk key: never renamed, never reused.
var balloonStandSacrificed = effects.RegisterSacrificedOne("sacrifice/f015-balloon-stand", func(ctx *effects.Context, _ uuid.UUID) error {
	for _, t := range ctx.ModeTargets(0) {
		if t.Kind == game.TargetCard && ctx.IsTargetLegal(t) {
			return effects.GrantKeywordUntilEOT{Target: t.ID, Keywords: []string{"flying"}, Label: "Balloon Stand — gains flying until end of turn"}.Apply(ctx)
		}
	}
	return nil
})
