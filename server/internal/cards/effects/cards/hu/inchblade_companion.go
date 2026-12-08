package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Inchblade Companion — Artifact Creature — Equipment Insect {W} 1/1
// (Alchemy: Kamigawa, S8-23):
//
//	"Equipped creature gets +1/+1.
//	 Whenever Inchblade Companion becomes attached to a creature, create
//	 a token that's a copy of Inchblade Companion, except it doesn't have
//	 this ability. This ability triggers only once each turn.
//	 Reconfigure {2}"
//
// The token copy leaves this trigger (row 0 of its triggered abilities)
// out of its copiable values (effects.ExceptLacksOwnAbility, CR 707.9b),
// so the token, and any copy of the token, never makes another. The copy
// is of the Companion as it is now, or as it last existed if it has left
// (CR 608.2h). Reconfigure is the shared keyword (CR 702.151).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d0ba1cd8-f81f-47a5-bcdc-4af918bfabfa",
		Name:         "Inchblade Companion",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.PumpAttached(1, 1)},
		Triggered: []game.TriggeredAbility{
			effects.TriggersOnlyOnceEachTurn(effects.On(game.EventAttach, effects.ThisBecameAttachedToACreature,
				"Inchblade Companion — create a token that's a copy of it, except it doesn't have this ability",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.CreateTokenCopy{
						Controller: ctx.Controller(),
						Copy:       ctx.Source(),
						N:          1,
						Except:     effects.ExceptLacksOwnAbility(game.AbilitySlotTriggered, 0),
					}.Apply(ctx)
				})),
		},
		Activated: effects.Reconfigure("{2}"),
	})
}
