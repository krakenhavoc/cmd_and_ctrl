package cardsbu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Carmen, Cruel Skymarcher — Legendary Creature — Vampire Soldier
// {3}{W}{B}, 2/2 (EDHREC rank 2806):
//
//	"Flying
//	 Whenever a player sacrifices a permanent, put a +1/+1 counter on
//	 Carmen and you gain 1 life.
//	 Whenever Carmen attacks, return up to one target permanent card
//	 with mana value less than or equal to Carmen's power from your
//	 graveyard to the battlefield."
//
// The aristocrats commander that grows on everyone's sacrifices and
// then reanimates on the attack. Two triggers:
//
//   - The sacrifice trigger is Mayhem Devil's: any player, any
//     permanent — a Treasure cracked for mana, a fetchland, an edict.
//     The counter lands only if Carmen is still on the battlefield;
//     the life is gained either way.
//   - The attack trigger targets a permanent card in the controller's
//     graveyard whose mana value is at most this Carmen's own power,
//     judged as the target is chosen and again at resolution (CR
//     608.2b), so a shrink in response can make the target illegal.
//     Once she has left it is the power she last had (CR 608.2h). "Up to one" is a Min-0 target; with
//     nothing chosen the ability does nothing. The card returns under
//     its owner's control, which is the controller's ("your
//     graveyard"), through the ordinary reanimation path.
//
// The sacrifice trigger declares Fires opponent_sacrifice with LifeGain
// 1 (#6724): it fires on every player's sacrifice, so for each permanent
// an opponent of Carmen's controller sacrifices it gains that 1, and a
// bot draining Carmen's controller out with sacrifices counts the life
// each one gives back. The controller's own sacrifices are left out of
// the declaration, which makes it a lower bound.
//
// The sacrifice trigger is an effects.Do of CounterOnThis and GainLife,
// Moonstone Eulogist's steps, so it declares a footprint and the
// trigger-order check can compare it with a drain or a Treasure beside
// it (#8652). It was a closure that asked beside anything.
//
// The attack trigger is effects.ReturnTargetUpToSourcePower, so the
// trigger-order check reads it beside Clavileño's type change on another
// Vampire (#10216).
//
// An Aura returned this way chooses what it enchants as it enters
// (CR 303.4f, #3158); with nothing to enchant it stays in the graveyard
// (CR 303.4g).
const b26CarmenOracle = "84c24e62-26bd-4ca4-b6b9-d31e2065f13b"

func init() {
	gain := effects.On(game.EventSacrifice, func(ev game.Event, _ *game.Card, _ game.Characteristic, _ *game.Game) bool {
		return ev.Kind == game.EventSacrifice && ev.CardID != uuid.Nil
	}, "Carmen, Cruel Skymarcher — +1/+1 counter and 1 life",
		effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1}, effects.GainLife{Amount: 1}))
	gain.Purpose = game.Purpose{Fires: game.FiresOpponentSacrifice, LifeGain: 1}
	effects.Register(effects.Spec{
		OracleID:        b26CarmenOracle,
		Name:            "Carmen, Cruel Skymarcher",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			gain,
			{
				Watches: []game.EventKind{game.EventAttack},
				AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
					return effects.AttackDeclared(ev, source)
				},
				Targets: effects.B26CarmenAttackTarget(),
				Key:     "Carmen, Cruel Skymarcher — return a permanent card to the battlefield",
				Effect:  effects.Do(effects.ReturnTargetUpToSourcePower{}),
			},
		},
	})
}
