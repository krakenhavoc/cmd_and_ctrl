package cardsdi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Draconic Fealty — Sorcery {B} (Alchemy: Tarkir, S82 GAP7 f100, #6479):
//
//	"As an additional cost to cast this spell, you may behold a Dragon.
//	 Target player discards a card with the greatest mana value among cards in
//	 their hand. If a Dragon was beheld, exile that player's graveyard."
//
// The behold is the shared optional additional cost (CR 701.4a); whether it was
// taken is a fact about the announcement (CR 701.4b), asked as the spell
// resolves. The target player chooses among the cards in their hand whose mana
// value ties for the greatest (no prompt when one card does; an empty hand
// discards nothing). The graveyard is exiled only after the discard is done, so
// the discarded card goes too: that clause is the discard's keyed tail.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:      "98604673-62a5-40e7-bbb6-c8ede6e8add5",
		Name:          "Draconic Fealty",
		Completeness:  effects.CompletenessFull,
		OptionalCosts: []game.AdditionalCost{effects.OptionalBehold("a", "Dragon")},
		Targets:       effects.TargetPlayer("target player"),
		Purpose:       effects.ForTargets(game.TargetPurpose{Slot: 0, Discards: 1}),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			victim, ok := effects.FirstLegalPlayerTarget(ctx)
			if !ok {
				return nil
			}
			after := game.KeyedTail{}
			if ctx.WasBeheld() {
				after = ctx.ItemTail(draconicFealtyExile)
			}
			return draconicFealtyDiscard(ctx, victim, after)
		},
	})
}

// draconicFealtyDiscard has `player` discard a card with the greatest mana
// value in their hand, then runs `after`.
func draconicFealtyDiscard(ctx *effects.Context, player uuid.UUID, after game.KeyedTail) error {
	g := ctx.Game
	p := g.PlayerByIDForEffect(player)
	var tied []uuid.UUID
	if p != nil {
		top := -1
		for _, c := range p.Hand.Cards {
			switch mv := c.ManaValue(); {
			case mv > top:
				top, tied = mv, []uuid.UUID{c.InstanceID}
			case mv == top:
				tied = append(tied, c.InstanceID)
			}
		}
	}
	switch len(tied) {
	case 0:
		return after.Run(g, nil)
	case 1:
		return g.DiscardCardsKeyedForEffect(player, tied, ctx.Source(), after)
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  player,
		Source:   ctx.Source(),
		Question: "Draconic Fealty — discard a card with the greatest mana value among cards in your hand",
		Cards:    tied,
		Min:      1,
		Max:      1,
		LiveZone: game.ZoneHand,
		ThenKey:  draconicFealtyPicked,
		Asked:    game.NewAskedItem(ctx.Item),
	})
	return nil
}

// draconicFealtyPicked discards the pick, then finishes the spell. An on-disk
// key: never renamed, never reused.
var draconicFealtyPicked = effects.AskedPick("choose-cards/draconic-fealty-discard", func(ctx *effects.Context, r game.CardsChosen) error {
	after := game.KeyedTail{}
	if ctx.WasBeheld() {
		after = ctx.ItemTail(draconicFealtyExile)
	}
	if len(r.Picked) == 0 {
		return after.Run(ctx.Game, nil)
	}
	return ctx.Game.DiscardCardsKeyedForEffect(r.Chooser, r.Picked, r.Source, after)
})

// draconicFealtyExile is "exile that player's graveyard", after the discard.
// The player is the spell's target. An on-disk key: never renamed, never
// reused.
var draconicFealtyExile = effects.CardTail("draconic-fealty/exile-graveyard", func(ctx *effects.Context, _ game.TailOutcome) error {
	victim, ok := effects.FirstLegalPlayerTarget(ctx)
	if !ok {
		return nil
	}
	return effects.ExileGraveyardForEffect(ctx.Game, ctx.Item, victim)
})
