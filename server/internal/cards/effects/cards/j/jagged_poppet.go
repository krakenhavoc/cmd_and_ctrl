package cardsj

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Jagged Poppet — Creature — Ogre Warrior {1}{B}{R}, 3/4 (Dissension, S82 OLD
// gap d072, #5598):
//
//	"Whenever this creature is dealt damage, discard that many cards.
//	 Hellbent — Whenever this creature deals combat damage to a player, if you
//	 have no cards in hand, that player discards cards equal to the damage."
//
// The first trigger waits for the batch of damage the Poppet takes at the same
// time and reads the total (Barbed Servitor's ThatMuchDamage), then its
// controller discards that many cards of their choice (CR 701.9b; all of a
// smaller hand). The second is Headless Specter's hellbent intervening "if"
// (CR 603.4: checked as it triggers and again as it resolves) with the damaged
// player choosing their discards, as many as the combat damage dealt.
//
// No simplification.
func init() {
	const dealt = "Jagged Poppet — discard that many cards"
	effects.Register(effects.Spec{
		OracleID:     "4beec1a6-a9c6-471f-b6fa-c754a42ad227",
		Name:         "Jagged Poppet",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			{
				Watches:     []game.EventKind{game.EventDealDamage},
				DamageWatch: game.DamageWatch{DealtToSelfOnly: true}, // #9896
				AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
					return effects.B35SelfWasDealtDamage(ev, source)
				},
				Key:        dealt,
				AtBatchEnd: effects.ThatMuchDamage(),
				Effect: func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil || item.Trigger.Event.Amount <= 0 {
						return nil
					}
					g.QueueDiscardChoiceForEffect(game.DiscardPrompt{
						Player: item.Controller,
						Source: item.SourceCardID,
						N:      item.Trigger.Event.Amount,
					})
					return nil
				},
			},
			effects.InterveningIfPlayers("you have no cards in hand",
				effects.PlayerReads{effects.HandAtMost(game.FootprintYou)},
				func(g *game.Game, you uuid.UUID) bool { return effects.R35YouHaveNoCardsInHand(g, you, uuid.Nil) },
				effects.WheneverThisDealsCombatDamageToAPlayer("Jagged Poppet — Hellbent: that player discards cards equal to the damage",
					effects.OldD072DamagedPlayerDiscardsThatMany)),
		},
	})
}
