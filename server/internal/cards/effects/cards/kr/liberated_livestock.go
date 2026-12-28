package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Liberated Livestock — Creature — Cat Bird Ox {5}{W}, 4/6 (Wilds of
// Eldraine Commander, #5368):
//
//	"When this creature dies, create a 1/1 white Cat creature token with
//	 lifelink, a 1/1 white Bird creature token with flying, and a 2/4
//	 white Ox creature token. For each of those tokens, you may put an Aura
//	 card from your hand and/or graveyard onto the battlefield attached to
//	 it."
//
// The three tokens are created in the printed order. Then each, in that
// order, offers one choice: any Aura card in my hand or my graveyard, or
// none (the offer is made only when there is a card to put, and a token that
// has already left gets none). The pick goes onto the battlefield attached to
// that token (CR 303.4f: the effect names the host, so the Aura is not asked
// for one); an Aura that can't legally enchant it stays where it was
// (CR 303.4i), and a card already put for an earlier token is gone from the
// pool. The rest of the walk is carried as the list of tokens still to
// offer, as data, so a table waiting on a pick is a restore point.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d080cb03-b3e5-42e8-b289-2ce2151b4cb8",
		Name:         "Liberated Livestock",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			// #8834: the Cat, Bird and Ox it leaves, declared; sizes differ, so none given.
			effects.TriggerWithPurpose(effects.WhenThisDies("Liberated Livestock — create a Cat, a Bird and an Ox; for each, you may put an Aura card from your hand and/or graveyard onto the battlefield attached to it",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					var groups []game.TokenGroup
					for _, tmpl := range []game.Card{
						effects.TokenCard("1/1 white Cat with lifelink"),
						effects.TokenCard("1/1 white Bird with flying"),
						effects.TokenCard("2/4 white Ox"),
					} {
						groups = append(groups, game.TokenGroup{Template: ctx.TextToken(tmpl), Count: 1})
					}
					// One creation: the three enter together, and the offers
					// wait for them.
					return g.CreateTokensKeyedForEffect(game.TokenCreation{
						Controller: ctx.Controller(), Source: ctx.Source(), Groups: groups,
					}, ctx.ItemTail(liberatedLivestockOffers))
				}),
				game.Purpose{Fires: game.FiresSelfDies, Tokens: 3, CreatureTokens: 3}),
		},
	})
}

// liberatedLivestockOffers is "for each of those tokens, you may put an Aura
// card …", over the tokens that entered. An on-disk key: never renamed, never
// reused.
var liberatedLivestockOffers = effects.CardTail("then/liberated-livestock-offers", func(ctx *effects.Context, o game.TailOutcome) error {
	return effects.Cmdr2B19OfferAuraForNextToken(ctx.Game, ctx.Controller(), ctx.Source(), o.IDs)
})
