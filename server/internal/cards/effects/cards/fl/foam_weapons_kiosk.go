package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Foam Weapons Kiosk — Artifact — Attraction (Unfinity, S82 #6479):
//
//	"Visit — Put a +1/+1 counter on target creature you control. That creature
//	 gains vigilance until end of turn."
//
// The counter and the keyword land on the one target, if it is still a legal
// target as the visit resolves (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "91da3f60-733f-42f9-9614-547ce53c0d7e",
		Name:         "Foam Weapons Kiosk",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.Visit("Foam Weapons Kiosk", func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id, ok := effects.B16FirstLegalTargetCard(ctx)
				if !ok {
					return nil
				}
				if err := (effects.AddCounter{Target: id, Kind: game.CounterPlusOne, N: 1}).Apply(ctx); err != nil {
					return err
				}
				return effects.GrantKeywordUntilEOT{Target: id, Keywords: []string{"vigilance"}, Label: "Foam Weapons Kiosk — gains vigilance until end of turn"}.Apply(ctx)
			}), effects.TargetCreature("target creature you control", effects.YouControl())),
		},
	})
}
