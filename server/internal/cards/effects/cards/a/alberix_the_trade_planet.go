package cardsa

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Alberix, the Trade Planet — World Enchantment {2}{U}{U} (Mystery
// Booster 2 playtest, #5465):
//
//	"Planet (When this permanent enters, exile the top five cards of your
//	 library as its resources.)
//	 Trade Routes — At the beginning of your precombat main phase, choose
//	 one —
//	 • Discard a card. If you do, put two of Alberix's resources into its
//	   owner's hand.
//	 • Exile the top card of your library as a resource."
//
// A resource is a card exiled with this permanent: the linked exile of
// CR 607.2a (game.ExileLinkedKeyedForEffect), tied to this object, so a
// new Alberix (CR 400.7) has none, and the cards are face up in exile as
// any exiled card is. "Two of Alberix's resources" are the controller's
// pick, two of them or all of them when fewer remain, and each goes to
// its owner's hand. Nothing goes to hand unless a card was discarded.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "69c8ec4d-d720-4607-abce-9d241ad3b00a",
		Name:         "Alberix, the Trade Planet",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, effects.Self, "Alberix, the Trade Planet — planet: exile the top five cards of your library as its resources",
				alberixExileTop(5)),
			alberixTradeRoutes(),
		},
	})
}

// alberixTradeRoutes is the precombat main trigger with its two bullets.
func alberixTradeRoutes() game.TriggeredAbility {
	t := effects.AtYourPrecombatMain("Alberix, the Trade Planet — Trade Routes: choose one",
		func(_ *game.Game, _ *game.StackItem) error { return nil })
	t.Modes = effects.ChooseOne(
		effects.ModeDoing("Discard a card. If you do, put two of Alberix's resources into its owner's hand.", nil,
			func(item *game.StackItem, ctx *effects.Context, _ int) error {
				return ctx.Game.PlayerDiscardsThenKeyedForEffect(game.DiscardPrompt{
					Player: item.Controller,
					Source: item.SourceCardID,
					N:      1,
					Asked:  game.NewAskedItem(item),
				}, alberixDiscarded, nil)
			}),
		effects.ModeDoing("Exile the top card of your library as a resource.", nil,
			func(item *game.StackItem, ctx *effects.Context, _ int) error {
				return alberixExileTop(1)(ctx.Game, item)
			}),
	)
	return t
}

// alberixExileTop exiles the top n cards of the controller's library as
// resources of the ability's source. A library with fewer exiles what it
// has.
func alberixExileTop(n int) effects.Effect {
	return func(g *game.Game, item *game.StackItem) error {
		p := g.PlayerByIDForEffect(item.Controller)
		if p == nil || p.Library == nil {
			return nil
		}
		var ids []uuid.UUID
		for i := 0; i < n && i < len(p.Library.Cards); i++ {
			// The library's top is the LAST element.
			ids = append(ids, p.Library.Cards[len(p.Library.Cards)-1-i].InstanceID)
		}
		if len(ids) == 0 {
			return nil
		}
		link, _ := effects.NewContext(g, item).SourceRef()
		return g.ExileLinkedKeyedForEffect(link, ids, game.KeyedTail{})
	}
}

// alberixDiscarded is "If you do, put two of Alberix's resources into its
// owner's hand": the controller picks two of the cards exiled with the
// source (all of them when fewer remain). An on-disk key.
var alberixDiscarded = game.RegisterDiscardThen("choose-cards/alberix-the-trade-planet-discarded", func(g *game.Game, r game.DiscardsDone) error {
	if len(r.Discarded.By(r.Player)) == 0 || r.Item == nil {
		return nil
	}
	ref, ok := effects.NewContext(g, r.Item).SourceRef()
	if !ok {
		return nil
	}
	src := game.PermissionCardRef(ref)
	var ids []uuid.UUID
	for _, c := range g.ExiledWithForEffect(src) {
		ids = append(ids, c.InstanceID)
	}
	if len(ids) == 0 {
		return nil
	}
	n := min(2, len(ids))
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  r.Player,
		Source:   r.Item.SourceCardID,
		Question: "Alberix, the Trade Planet — put two of Alberix's resources into their owner's hand",
		Cards:    ids,
		Min:      n,
		Max:      n,
		LiveZone: game.ZoneExile,
		ThenKey:  alberixResourcesChosen,
		Asked:    game.NewAskedItem(r.Item),
	})
	return nil
})

// alberixResourcesChosen puts the picked resources into their owners'
// hands. An on-disk key.
var alberixResourcesChosen = effects.AskedPick("choose-cards/alberix-the-trade-planet-resources", func(ctx *effects.Context, r game.CardsChosen) error {
	if len(r.Picked) == 0 {
		return nil
	}
	return ctx.Game.BounceCardsToHandKeyedForEffect(r.Picked, game.KeyedTail{})
})
