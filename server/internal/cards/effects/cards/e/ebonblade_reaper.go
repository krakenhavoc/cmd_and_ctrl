package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ebonblade Reaper — Creature — Human Cleric {2}{B}, 1/1 (Onslaught):
//
//	"Whenever this creature attacks, you lose half your life, rounded up.
//	 Whenever this creature deals combat damage to a player, that player
//	 loses half their life, rounded up.
//	 Morph {3}{B}{B}"
//
// Two printed triggers, two registered ones. The halving is Alpharael's
// (PlayerLosesHalfTheirLife) read as the ability resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "86fd4652-a629-429a-bf95-0b8724708a71",
		Name:             "Ebonblade Reaper",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{3}{B}{B}")},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks("Ebonblade Reaper — you lose half your life, rounded up",
				func(g *game.Game, item *game.StackItem) error {
					return effects.PlayerLosesHalfTheirLife(g, item, item.Controller)
				}),
			// #6791: declared, so a bot that blocks counts the half its life
			// the hit takes.
			effects.TriggerWithPurpose(effects.WheneverThisDealsCombatDamageToAPlayer("Ebonblade Reaper — that player loses half their life, rounded up",
				effects.Do(effects.TheDamagedPlayerLosesHalfTheirLife{})), game.Purpose{Fires: game.FiresCombatDamageToPlayer, HalvesLife: true}),
		},
	})
}
