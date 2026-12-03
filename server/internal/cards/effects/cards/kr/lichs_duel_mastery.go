package cardskr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lich's Duel Mastery — Legendary Enchantment {3}{B}{B}{B} (Mystery Booster
// 2 playtest card, S82 #5465):
//
//	Hexproof
//	When Lich's Duel Mastery enters the battlefield, exile the top five
//	cards of your library face down as shields.
//	If you would lose life, instead put one of your shields into your
//	hand. If you can't, sacrifice Lich's Duel Mastery.
//	When Lich's Duel Mastery leaves the battlefield, you lose the game.
//
// "Shields" are the cards this permanent exiled face down: a linked exile
// (ExileTopFaceDownLinkedFrom, CR 607.2a), so the replacement reads them
// back as the cards exiled with this object, and a new Lich's Duel Mastery
// has none. Nobody may look at a face-down exiled card (CR 406.3), so which
// shield goes to hand is no decision anyone can make with information: the
// replacement takes the most recently exiled one.
//
// The replacement replaces every loss of life, damage and payments
// included (CR 119.4: a payment is a loss; a replaced payment is still
// paid). The loss is replaced whether or not a shield is left: with none,
// the permanent is sacrificed instead, and its leaving triggers the loss of
// the game.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "04a7c544-5db7-4d9e-afb7-4ea526bf34b5",
		Name:            "Lich's Duel Mastery",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"hexproof"},
		Replacements: []game.ReplacementEffect{{
			Watches: []game.EventKind{game.EventChangeLife},
			AppliesTo: func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) bool {
				return ev.Kind == game.RepEventLife && ev.LifeDelta < 0 && src != nil && ev.LifePlayer == src.Controller
			},
			Replace: lichsDuelMasteryShield,
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
				return src.Controller
			},
			Label: "Lich's Duel Mastery: if you would lose life, instead put one of your shields into your hand; if you can't, sacrifice it",
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Lich's Duel Mastery — exile the top five cards of your library face down as shields",
				func(g *game.Game, item *game.StackItem) error {
					return effects.ExileTopFaceDownLinkedFrom(g, item.SourceCardID, item.Controller, 5)
				}),
			effects.WhenThisLeaves("Lich's Duel Mastery — you lose the game", effects.Do(effects.LoseTheGame{})),
		},
	})
}

// lichsDuelMasteryShield is the replacement's "instead": no life is lost,
// and the newest shield goes to its owner's hand, or the permanent is
// sacrificed when none is left.
func lichsDuelMasteryShield(ev *game.ReplacementEvent, g *game.Game, src *game.Card) error {
	if ev.LifePayment {
		ev.LifeDelta = 0
	} else {
		ev.Cancel()
	}
	shields := g.ExiledWithForEffect(game.PermissionCardRef{ID: src.InstanceID, Epoch: src.ObjectEpoch})
	if len(shields) == 0 {
		return g.SacrificePermanentForEffect(src.InstanceID)
	}
	return g.BounceToHandForEffect(shields[len(shields)-1].InstanceID)
}
