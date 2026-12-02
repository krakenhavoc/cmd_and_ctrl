package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Whetwheel — Artifact {4} (Future Sight, #5594):
//
//	"{X}{X}, {T}: Target player mills X cards.
//	 Morph {3}"
//
// "{X}{X}" is two X slots, so X=3 costs six mana (Blast Zone's cost), and X is
// read as the ability resolves (CR 107.3). The player is chosen as it is
// activated and judged again as it resolves (CR 608.2b); a library with fewer
// cards mills what it has (CR 701.17b). Morph lets it be cast face down as a
// 2/2 creature for {3} and turned face up for {3}; face down it has no
// abilities (CR 708.2a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "c5b0cd1c-6f9b-4b48-9430-af78731e1a45",
		Name:             "Whetwheel",
		Completeness:     effects.CompletenessFull,
		XMatters:         true,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{3}")},
		Activated: []effects.ActivatedAbility{{
			Label:   "{X}{X}, {T}: Target player mills X cards.",
			Cost:    effects.Plus(effects.ManaCost("{X}{X}"), effects.TapCost()),
			Targets: effects.TargetPlayer("target player"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				for _, t := range ctx.LegalTargets() {
					if t.Kind == game.TargetPlayer {
						return effects.MillCards{Player: t.ID, N: ctx.X()}.Apply(ctx)
					}
				}
				return nil
			},
		}},
	})
}
