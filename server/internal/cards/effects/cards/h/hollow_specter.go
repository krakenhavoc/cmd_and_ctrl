package cardsh

import (
	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hollow Specter — Creature — Specter {1}{B}{B}, 2/2 (Legions, S82 OLD gap
// batch d034, #5609):
//
//	"Flying
//	 Whenever this creature deals combat damage to a player, you may pay {X}. If
//	 you do, that player reveals X cards from their hand and you choose one of
//	 them. That player discards that card."
//
// X is the payment prompt's number, capped at the cards in that player's hand
// (paying more reveals no more). The damaged player picks which X cards to show
// (all of them when X reaches their hand), the Specter's controller picks one of
// those, and it is discarded. Paying {0} reveals nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "797aed94-c409-4441-88c1-baba7e212696",
		Name:            "Hollow Specter",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisDealsCombatDamageToAPlayer("Hollow Specter — you may pay {X}; that player reveals X cards from their hand and you choose one of them; they discard it",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					player := ctx.Trigger().Event.Target
					hand := effects.CardsInHand(g, player)
					if hand == 0 {
						return nil
					}
					return effects.MayPayX{
						Cost:  "{X}",
						Max:   hand,
						Label: "Hollow Specter",
						Buys:  "that player reveals X cards from their hand and you choose one of them to be discarded",
						Goal:  effects.XAsHighAsYouCan,
						Unit:  game.PayAmountCards,
						Then:  hollowSpecterPaid,
					}.Apply(ctx)
				}),
		},
	})
}

// hollowSpecterPaid is the paid half, keyed: the damaged player is read off the
// asking trigger's combat-damage event. An on-disk key: never renamed, never reused.
var hollowSpecterPaid = effects.PayUnlessBranches("pay-unless/hollow-specter-reveal",
	func(ctx *effects.Context, r game.PayUnlessAnswer) error {
		player := ctx.Trigger().Event.Target
		if r.Number <= 0 || player == uuid.Nil {
			return nil
		}
		return hollowSpecterReveal.Ask(ctx, player, r.Number)
	}, nil)

var hollowSpecterReveal = effects.NewRevealFromHandPick("Hollow Specter", "discards",
	"choose-cards/hollow-specter-reveal", "choose-cards/hollow-specter-discard",
	func(ctx *effects.Context, owner, card uuid.UUID) error {
		return ctx.Game.DiscardCardsKeyedForEffect(owner, []uuid.UUID{card}, ctx.Source(), game.KeyedTail{})
	})
