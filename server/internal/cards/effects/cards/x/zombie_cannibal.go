package cardsx

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Zombie Cannibal — Creature — Zombie {B}, 1/1 (Odyssey, #5613):
//
//	"Whenever this creature deals combat damage to a player, you may exile target
//	 card from that player's graveyard."
//
// Skirk Commando's damage trigger: the target is a card in the damaged player's
// graveyard (a clause that is a fact about what happened, TargetsFrom), the "may"
// is asked as it resolves (CR 603.5), and a target that has left its graveyard is
// skipped (CR 608.2b).
//
// No simplification.
func init() {
	const name = "Zombie Cannibal"
	effects.Register(effects.Spec{
		OracleID:     "baab3245-6616-4a4a-a168-3215a7878073",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Optional(game.TriggeredAbility{
				Watches:     []game.EventKind{game.EventDealDamage},
				DamageWatch: game.DamageWatch{CombatOnly: true},
				AppliesTo:   effects.ThisDealtCombatDamageToAPlayer,
				TargetsFrom: func(tc game.TriggerContext, _ *game.Card, _ *game.Game) *game.TargetSpec {
					return effects.TargetCardInGraveyard("target card from that player's graveyard", effects.OwnedBy(tc.Event.Target))
				},
				Key:    name + " — exile target card from that player's graveyard",
				Effect: effects.ExileTargetCards,
			}, name+" — exile target card from that player's graveyard?"),
		},
	})
}
