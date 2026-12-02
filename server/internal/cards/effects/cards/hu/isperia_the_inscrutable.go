package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Isperia the Inscrutable — Legendary Creature — Sphinx {1}{W}{W}{U}{U}, 3/6
// (Dissension, S82 OLD gap d072, #5598):
//
//	"Flying
//	 Whenever Isperia deals combat damage to a player, choose a card name. That
//	 player reveals their hand. If a card with the chosen name is revealed this
//	 way, search your library for a creature card with flying, reveal it, put it
//	 into your hand, then shuffle."
//
// Ancient Vendetta's keyed name choice (any card name, lands included), then the
// hand is revealed (RevealHandForEffect) and, if one of its cards has that name
// (CR 201.2), the controller searches for a flying creature card, reveals it,
// puts it into their hand and shuffles. The search is "search … for a creature
// card with flying": a search with nothing to find still shuffles.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "7aa39b85-6646-4365-99c3-9de31ab0594f",
		Name:            "Isperia the Inscrutable",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisDealsCombatDamageToAPlayer("Isperia — choose a card name; that player reveals their hand; if a card with that name is revealed, search for a creature card with flying",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil || g.PlayerByIDForEffect(item.Trigger.Event.Target) == nil {
						return nil
					}
					ctx := effects.NewContext(g, item)
					g.QueueCardNameChoiceKeyedForEffect(ctx.Controller(), ctx.Source(),
						"Isperia the Inscrutable — choose a card name",
						effects.WithCarry(ctx.ItemTail(isperiaNamed), item.Trigger.Event.Target))
					return nil
				}),
		},
	})
}

var isperiaNamed = effects.CardTail("then/s82-old-d072-isperia-named", func(ctx *effects.Context, o game.TailOutcome) error {
	victim, name := effects.TailCarry0(o), o.Tail.Word
	p := ctx.Game.PlayerByIDForEffect(victim)
	if p == nil || p.Hand == nil || name == "" {
		return nil
	}
	ctx.Game.RevealHandForEffect(victim)
	found := false
	for _, c := range p.Hand.Cards {
		if game.CardNameMatches(c, name) {
			found = true
			break
		}
	}
	if !found {
		return nil
	}
	return effects.SearchLibrary{
		Player: ctx.Controller(),
		Predicate: func(c game.Card) bool {
			return c.IsCreature() && game.HasKeyword(&c, "flying")
		},
		Dest:    game.ZoneHand,
		Limit:   1,
		Reveal:  true,
		Shuffle: true,
		Reason:  "Isperia the Inscrutable — search your library for a creature card with flying",
	}.Apply(ctx)
})
