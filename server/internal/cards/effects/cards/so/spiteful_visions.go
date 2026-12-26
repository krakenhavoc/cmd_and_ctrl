package cardsso

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Spiteful Visions — Enchantment {2}{B/R}{B/R} (EDHREC rank 2303):
//
//	"At the beginning of each player's draw step, that player draws
//	 an additional card.
//	 Whenever a player draws a card, this enchantment deals 1 damage
//	 to that player."
//
// Howling Mine with a tax on every card. Two triggers:
//
//   - The extra draw is Howling Mine's draw-step trigger without
//     the intervening-if: EACH player's draw step, the drawer is the
//     event's Actor rather than the controller, and the trigger
//     arrives after the turn-based draw (CR 504.1 does not use the
//     stack), which is what "an additional card" means.
//   - The damage is "whenever a player draws" — anyone's draw, the
//     controller's included, one event per card, so a draw-three is
//     three damage. Dealt by the enchantment, so it is noncombat
//     damage from a black-and-red source and a prevention shield
//     sees it. The extra draw above is itself a draw and is taxed,
//     as printed. It declares opponent_draw with DrawerAnyPlayer
//     (#6610), so a bot counts it in a draw it forces.
//
// The damage is a Do of DamageThePlayerWhoDrew, so it declares a
// footprint; the trigger-order check reads the damage each extra draw
// adds as one more item of the batch (#8152, ADR 0018's fifty-eighth
// amendment), and a draw step under Spiteful Visions doesn't ask.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "922cf963-2b1b-43ad-819e-6e49133e6aae",
		Name:         "Spiteful Visions",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			{
				Watches: []game.EventKind{game.EventBeginDrawStep},
				AppliesTo: func(ev game.Event, _ *game.Card, _ game.Characteristic, _ *game.Game) bool {
					return ev.Actor != uuid.Nil
				},
				Key:     "Spiteful Visions — that player draws an additional card",
				Purpose: game.Purpose{DrawStepDraws: 1}, // #7974
				Effect:  effects.Do(effects.TheDrawStepPlayerDraws{N: 1}),
			},
			{
				Watches: []game.EventKind{game.EventDrawCard},
				AppliesTo: func(ev game.Event, _ *game.Card, _ game.Characteristic, _ *game.Game) bool {
					return ev.Actor != uuid.Nil
				},
				Key:     "Spiteful Visions — 1 damage to the player who drew",
				Purpose: game.Purpose{Fires: game.FiresOpponentDraw, DrawerLosesLife: 1, DrawerAnyPlayer: true},
				Effect:  effects.Do(effects.DamageThePlayerWhoDrew{N: 1}),
			},
		},
	})
}
