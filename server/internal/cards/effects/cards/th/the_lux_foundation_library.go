package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Lux Foundation Library — Plane — The Library (Doctor Who, S82 #5473):
//
//	"Players have no maximum hand size.
//	 Whenever a creature you control deals combat damage to a player, you
//	 may draw a card.
//	 Whenever chaos ensues, put a shadow counter on target creature."
//
// A plane (ADR 0216 §6). The static is the shared "players have no
// maximum hand size" (the hand-size fold reads a face-up plane as it does
// an emblem). The draw triggers once per creature that connects (CR
// 603.2c), as Bident of Thassa's does, and "you" is the planar
// controller. The chaos ability puts a shadow keyword counter (CR 122.1b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "68750b81-1309-4362-84b3-8835b3d71d28",
		Name:         "The Lux Foundation Library",
		Completeness: effects.CompletenessFull,
		HandSize:     []game.HandSizeStatic{effects.PlayersHaveNoMaxHandSize()},
		Triggered: []game.TriggeredAbility{
			effects.OptionalDraw(effects.On(game.EventDealDamage, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.CombatDamageToPlayerBy(ev, source.Controller, g)
			}, "The Lux Foundation Library — you may draw a card", effects.Do(effects.DrawCards{N: 1})),
				"The Lux Foundation Library — draw a card?", 1),
			effects.Targeting(effects.WheneverChaosEnsues("The Lux Foundation Library — put a shadow counter on target creature",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					t, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					return effects.AddCounter{Target: t, Kind: game.CounterShadow, N: 1}.Apply(ctx)
				}),
				effects.TargetCreature("target creature")),
		},
	})
}
