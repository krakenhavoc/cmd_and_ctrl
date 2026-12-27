package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Phage the Untouchable — Legendary Creature — Avatar Minion {3}{B}{B}{B}{B}, 4/4
// (Secret Lair Drop):
//
//	"When Phage enters, if you didn't cast it from your hand, you lose the game.
//	 Whenever Phage deals combat damage to a creature, destroy that creature. It
//	 can't be regenerated.
//	 Whenever Phage deals combat damage to a player, that player loses the game."
//
// The enters trigger is an intervening "if" (CR 603.4): it triggers only when the
// card's entry did not come from a cast from its owner's hand (Angel of the Dire
// Hour's test, B30CastFromHand, read again as it resolves), and its controller loses
// the game (LoseTheGame). The second is Voracious Cobra's trigger: the creature is
// named as the object it was when the damage was dealt (CR 510.2), so one that died to
// it, or left and returned, is not destroyed; the destruction ignores regeneration
// shields (CR 701.19c). The third makes the damaged player lose the game as it
// resolves, whoever controls Phage, even if Phage has left.
//
// No simplification.
func init() {
	const destroyLabel = "Phage the Untouchable — destroy the creature it dealt combat damage to; it can't be regenerated"
	effects.Register(effects.Spec{
		OracleID:     "09d01406-b529-4c3b-900e-d8c889a4c400",
		Name:         "Phage the Untouchable",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
				return effects.B06SelfETB(ev, source, lki, g) && !effects.B30CastFromHand(g, source.InstanceID)
			}, "Phage the Untouchable — if you didn't cast it from your hand, you lose the game",
				func(g *game.Game, item *game.StackItem) error {
					if effects.B30CastFromHand(g, item.SourceCardID) {
						return nil
					}
					return effects.LoseTheGame{Player: item.Controller}.Apply(effects.NewContext(g, item))
				}),
			{
				Watches:     []game.EventKind{game.EventDealDamage},
				DamageWatch: game.DamageWatch{CombatOnly: true},
				AppliesTo:   effects.ThisDealtCombatDamageToACreature,
				Key:         destroyLabel,
				Build: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
					item := game.NewTriggeredItem(source, destroyLabel)
					item.Params.Object = effects.DamagedCreatureRef(g, ev.Target)
					return item
				},
				Effect: effects.OldC003DestroyDamagedCreatureNoRegeneration,
			},
			effects.OnCombatDamage(effects.ThisDealtCombatDamageToAPlayer,
				"Phage the Untouchable — that player loses the game",
				func(g *game.Game, item *game.StackItem) error {
					loser := item.Trigger.Event.Target
					if g.PlayerByIDForEffect(loser) == nil {
						return nil
					}
					return effects.LoseTheGame{Player: loser}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
