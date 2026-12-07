package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Frogkin Kidnapper — Creature — Frog Rogue {1}{B} 2/1 (Mystery Booster 2
// playtest, S82 GAP9 h021):
//
//	"When Frogkin Kidnapper enters, target opponent reveals their hand.
//	 Choose a nonland card from it. Ransom that card. (Exile it. Its owner
//	 may pay {3} at any time to return it to their hand.)"
//
// S9-12's ransom (game/ransom.go): the chosen card is exiled with a
// ransom of {3} on it, and its owner may pay that as a special action any
// time they have priority to return it to their hand. The ransom stays
// with the card only while it sits in that exile (CR 400.7), and it does
// not depend on the Kidnapper staying on the battlefield.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ad2e7625-8651-43e6-86b4-d49ea1eb0244",
		Name:         "Frogkin Kidnapper",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisEnters("Frogkin Kidnapper — target opponent reveals their hand; choose a nonland card from it and ransom it",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						return effects.ChooseFromRevealedHand{
							Player: effects.TargetedPlayer(ctx),
							Filter: effects.Nonland(),
							Label:  "nonland card",
							Exile:  true,
							Then:   frogkinRansom,
						}.Apply(ctx)
					}),
				effects.TargetPlayer("target opponent", effects.Opponent())),
		},
	})
}

// frogkinRansom puts the ransom on the card the pick exiled. An on-disk
// key: never renamed, never reused.
var frogkinRansom = effects.RevealedPickThen("revealed-pick/s82-gap9-frogkin-kidnapper-ransom",
	func(ctx *effects.Context, pick game.RevealedPick) error {
		for _, c := range pick.Chosen {
			ctx.Game.RansomExiledCardForEffect(c.InstanceID, "{3}")
		}
		return nil
	})
