package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Canopy Crawler — Creature — Beast {3}{G}, 2/2 (Legions, S82 gap batch d031,
// #5609):
//
//	"Amplify 1 (As this creature enters, put a +1/+1 counter on it for each
//	 Beast card you reveal in your hand.)
//	 {T}: Target creature gets +1/+1 until end of turn for each +1/+1 counter on
//	 this creature."
//
// The count is read as the ability resolves, from the Crawler as it last existed
// (CR 608.2h), so one that has left still gives it. The target may be the
// Crawler itself.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7fc60ae2-75fc-49e1-9d56-aa5a43844210",
		Name:         "Canopy Crawler",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.Amplify("Canopy Crawler", 1, "Beast")},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Target creature gets +1/+1 until end of turn for each +1/+1 counter on this creature.",
			Cost:    effects.TapCost(),
			Targets: effects.TargetCreature("target creature"),
			Purpose: effects.ForTargets(effects.BenefitUntilEOT(0, 1, 1)),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				info, ok := ctx.SourcePermanent()
				if !ok {
					return nil
				}
				n := info.Counters[game.CounterPlusOne]
				id, ok := effects.B16FirstLegalTargetCard(ctx)
				if !ok || n <= 0 {
					return nil
				}
				return effects.BoostUntilEOT{Target: id, Power: n, Toughness: n, Label: "Canopy Crawler — +1/+1 for each +1/+1 counter"}.Apply(ctx)
			},
		}},
	})
}
