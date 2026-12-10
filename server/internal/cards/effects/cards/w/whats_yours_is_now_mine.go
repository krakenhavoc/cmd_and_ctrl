package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// What's Yours Is Now Mine — Scheme (Archenemy: Nicol Bolas, GAP7 batch f224,
// seam S7-19, #6479):
//
//	"When you set this scheme in motion, gain control of target creature an
//	 opponent controls and untap it."
//
// The theft states no duration, so it lasts for the rest of the game (CR
// 611.2a), pinned to the object it is now (CR 400.7). With the target gone by
// resolution nothing happens (CR 608.2b).
//
// No simplification.
func init() {
	const name = "What's Yours Is Now Mine"
	effects.Register(effects.Spec{
		OracleID:     "01c08e2c-6169-43bf-8388-32ef37f253c9",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenYouSetThisSchemeInMotion(name+" — gain control of target creature an opponent controls and untap it",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					target, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					if err := (effects.GainControl{Target: target, Duration: game.IndefiniteDuration(), Label: name + " — gain control"}).Apply(ctx); err != nil {
						return err
					}
					return effects.UntapTarget{Target: target}.Apply(ctx)
				}),
				effects.TargetCreature("target creature an opponent controls", effects.OpponentControls())),
		},
	})
}
