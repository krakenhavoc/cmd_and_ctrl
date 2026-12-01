package cardshu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ichorid — Creature — Horror {3}{B}, 3/1 (Eternal Masters, S82 gap batch
// c011, #5542):
//
//	"Haste
//	 At the beginning of the end step, sacrifice this creature.
//	 At the beginning of your upkeep, if this card is in your graveyard, you
//	 may exile a black creature card other than this card from your graveyard.
//	 If you do, return this card to the battlefield."
//
// The sacrifice is every player's end step (CR 513.1), and a no-op once Ichorid
// is gone or is a new object (CR 400.7). The upkeep ability works from the
// graveyard (Bloodghast's shape, CR 113.6k: "you" is the owner): the
// intervening "if" is the zone, checked as it triggers and again as it
// resolves (CR 603.4). The pick is zero or one black creature card of that
// graveyard other than Ichorid (Master Skald's prompt); only if a card really
// reached exile does Ichorid return, and only if it is still in the graveyard
// (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "5261ba70-b641-461d-9d9f-fce17764ad67",
		Name:            "Ichorid",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"haste"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBeginEndStep, func(game.Event, *game.Card, game.Characteristic, *game.Game) bool { return true },
				"Ichorid — sacrifice it",
				func(g *game.Game, item *game.StackItem) error {
					return effects.SacrificeThisIfStillHere(effects.NewContext(g, item))
				}),
			effects.InGraveyard(effects.AtYourUpkeep("Ichorid — you may exile a black creature card other than Ichorid from your graveyard; if you do, return Ichorid to the battlefield",
				ichoridOffer)),
		},
	})
}

// ichoridOffer asks for up to one black creature card of the controller's
// graveyard other than Ichorid.
func ichoridOffer(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	if z := g.FindCardZoneForEffect(item.SourceCardID); z == nil || z.Kind != game.ZoneGraveyard {
		return nil
	}
	me := ctx.Controller()
	var cards []uuid.UUID
	if p := g.PlayerByIDForEffect(me); p != nil && p.Graveyard != nil {
		for _, c := range p.Graveyard.Cards {
			if c.InstanceID != item.SourceCardID && c.HasCardType("creature") && c.HasColor(ctx.TextColor("B")) {
				cards = append(cards, c.InstanceID)
			}
		}
	}
	if len(cards) == 0 {
		return nil
	}
	_, err := g.ChooseCardsRunThenKeyedForEffect([]game.ChooseCardsPrompt{{
		Chooser:    me,
		FromPlayer: me,
		Source:     ctx.Source(),
		Question:   "Ichorid — you may exile a black creature card other than Ichorid from your graveyard to return Ichorid to the battlefield",
		Cards:      cards,
		Min:        0,
		Max:        1,
		Zone:       game.ZoneGraveyard,
	}}, ichoridExiled, ctx.Source(), ctx.RunData([]uuid.UUID{me}))
	return err
}

// ichoridExiled exiles the card picked, if any. An on-disk key.
var ichoridExiled = effects.RunThen("prompt-run/s82-old-c011-ichorid-exile", func(ctx *effects.Context, r game.RunDone) error {
	var chosen []uuid.UUID
	for _, player := range r.Carry {
		chosen = append(chosen, r.Picks().By(player)...)
	}
	if len(chosen) == 0 {
		return nil
	}
	return ctx.Game.ExileCardsKeyedForEffect(chosen, ctx.ItemTail(ichoridAfterExile))
})

// ichoridAfterExile returns Ichorid once a card really reached exile. An
// on-disk key.
var ichoridAfterExile = effects.CardTail("then/s82-old-c011-ichorid-return", func(ctx *effects.Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		if z := ctx.Game.FindCardZoneForEffect(id); z != nil && z.Kind == game.ZoneExile {
			return effects.ReturnThisCardFromYourGraveyard(ctx.Game, ctx.Item)
		}
	}
	return nil
})
