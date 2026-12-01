package cardsx

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Xantid Swarm — Creature — Insect {G}, 0/1 (Eternal Masters, S82 gap batch
// c011, #5542):
//
//	"Flying
//	 Whenever this creature attacks, defending player can't cast spells this
//	 turn."
//
// Silence's outright cast ban (game.CastBanOutright) on the player the Swarm
// is attacking, until end of turn (CR 611.2). A planeswalker or battle being
// attacked has a defending player too (CR 508.5): its controller or
// protector. A spell already on the stack is unaffected.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "13ba9ef8-2010-4d3f-8c62-85b7c5620031",
		Name:            "Xantid Swarm",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return effects.AttackDeclared(ev, source)
			}, "Xantid Swarm — defending player can't cast spells this turn",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil {
						return nil
					}
					defender := effects.B17DefendingPlayer(g, item.Trigger.Event)
					ctx := effects.NewContext(g, item)
					return effects.RestrictCasting{
						Player:   defender,
						Rule:     game.CastBanRule{Kind: game.CastBanOutright},
						Label:    "Xantid Swarm — can't cast spells this turn",
						Duration: effects.DurationUntilEndOfTurn(ctx),
					}.Apply(ctx)
				}),
		},
	})
}
