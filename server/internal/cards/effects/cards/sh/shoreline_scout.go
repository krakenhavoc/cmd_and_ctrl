package cardssh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Shoreline Scout — Creature — Merfolk Scout {U}, 1/1 (Jumpstart: Historic
// Horizons 2021 digital, Arena Alchemy; #6479):
//
//	"When Shoreline Scout enters the battlefield, you may exile a Merfolk card
//	 or a land card from your hand. If you do, conjure a card named Tropical
//	 Island into your hand.
//	 As long as another Merfolk or an Island entered the battlefield under your
//	 control this turn, Shoreline Scout gets +1/+0."
//
// The trigger asks at resolution over the Merfolk and land cards in the hand
// (a floor of zero is the "may"); the conjure follows only a card that really
// reached exile. The static reads the turn's entry tallies, which count each
// permanent by the subtypes it had as it entered: a Merfolk or an Island that
// has since left still counts, and the Scout itself is not "another", so when
// it entered this turn it takes one more Merfolk than the tally holds.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3c11111d-a651-4c7d-ad94-0688d63f6ebb",
		Name:         "Shoreline Scout",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Shoreline Scout — you may exile a Merfolk card or a land card from your hand; if you do, conjure a card named Tropical Island into your hand",
				shorelineScoutAsk),
		},
		Static: []game.StaticAbility{{
			Label:    "As long as another Merfolk or an Island entered the battlefield under your control this turn, Shoreline Scout gets +1/+0.",
			Layer:    game.Layer7PT,
			SubLayer: game.SubLayer7C_Modify,
			AppliesTo: func(target *game.Card, g *game.Game, source *game.Card) bool {
				return effects.SelfCreature(target, g, source) && shorelineScoutCondition(g, source)
			},
			Apply: effects.PumpBy(1, 0),
		}},
	})
}

// shorelineScoutCondition is "another Merfolk or an Island entered the
// battlefield under your control this turn".
func shorelineScoutCondition(g *game.Game, source *game.Card) bool {
	merfolk := g.EnteredWithSubtypeThisTurn(source.Controller, source.TextSubtype("Merfolk"))
	if g.EnteredThisTurn(source.InstanceID) {
		merfolk--
	}
	return merfolk > 0 || g.EnteredWithSubtypeThisTurn(source.Controller, source.TextSubtype("Island")) > 0
}

func shorelineScoutAsk(g *game.Game, item *game.StackItem) error {
	p := g.PlayerByIDForEffect(item.Controller)
	if p == nil || p.Hand == nil {
		return nil
	}
	var ids []uuid.UUID
	merfolk := g.TextReaderOfForEffect(item.SourceCardID).TextSubtype("Merfolk")
	for _, c := range p.Hand.Cards {
		if c.IsLand() || c.HasSubtype(merfolk) {
			ids = append(ids, c.InstanceID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  item.Controller,
		Source:   item.SourceCardID,
		Question: "Shoreline Scout — you may exile a Merfolk card or a land card from your hand to conjure a Tropical Island",
		Cards:    ids,
		Min:      0,
		Max:      1,
		LiveZone: game.ZoneHand,
		ThenKey:  shorelineScoutExiled,
		Asked:    game.NewAskedItem(item),
	})
	return nil
}

// shorelineScoutExiled exiles the chosen card and, if it reached exile,
// conjures a Tropical Island into the hand. An on-disk key.
var shorelineScoutExiled = effects.AskedPick("choose-cards/shoreline-scout-exile-to-conjure", func(ctx *effects.Context, r game.CardsChosen) error {
	if len(r.Picked) == 0 {
		return nil
	}
	if err := effects.NothingIfGone(ctx.Game.ExileCardForEffect(r.Picked[0])); err != nil {
		return err
	}
	if z := ctx.Game.FindCardZoneForEffect(r.Picked[0]); z == nil || z.Kind != game.ZoneExile {
		return nil
	}
	return effects.CheckConjure("Shoreline Scout", effects.Conjure{Names: []string{"Tropical Island"}, Zone: game.ZoneHand}).Apply(ctx)
})
