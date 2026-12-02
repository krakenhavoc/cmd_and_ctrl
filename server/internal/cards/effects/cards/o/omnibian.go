package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Omnibian — Creature — Frog {1}{G}{G}{U}, 3/3 (Dissension, S82 gap batch
// d073, #5598):
//
//	"{T}: Target creature becomes a Frog with base power and toughness 3/3
//	 until end of turn."
//
// Wild Shape's three mods on the target at one timestamp, as an
// until-end-of-turn record: base 3/3 at layer 7b (counters and pumps still
// apply on top), the creature type Frog replacing its other creature types at
// layer 4 (CR 205.1a; its card types stay, and "becomes a Frog" is not
// "loses all abilities"). Any creature may be the target, the Omnibian itself
// included, and a target that is illegal as the ability resolves is left
// alone (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "590a4c09-2d19-40db-8d0d-7765f3b63e38",
		Name:         "Omnibian",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Target creature becomes a Frog with base power and toughness 3/3 until end of turn.",
			Cost:    effects.TapCost(),
			Targets: effects.TargetCreature("target creature"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				for _, t := range ctx.LegalTargets() {
					if t.Kind != game.TargetCard {
						continue
					}
					return effects.UntilEndOfTurn(ctx, t.ID, nil, "Omnibian — a Frog with base power and toughness 3/3",
						game.SetBasePowerMod(3), game.SetBaseToughnessMod(3), game.SetCreatureTypesMod(ctx.TextSubtype("Frog")))
				}
				return nil
			},
		}},
	})
}
