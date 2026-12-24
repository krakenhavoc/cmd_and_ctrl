package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Currency Converter — Artifact {1} (batch 25, #387):
//
//	"Whenever you discard a card, you may exile that card from your
//	 graveyard.
//	 {2}, {T}: Draw a card, then discard a card.
//	 {T}: Put a card exiled with this artifact into its owner's
//	 graveyard. If it's a land card, create a Treasure token. If it's
//	 a nonland card, create a 2/2 black Rogue creature token."
//
// A looter that turns its own discards into a slow trickle of
// Treasures and Rogues instead of graveyard value.
//
// # This card needed nothing new either
//
// Declared skipped on batch 25 for "an 'exiled with this' record plus
// an exile-to-graveyard move" — the same seam Valakut Exploration sat
// on, and the same answer: b27ExiledWith (already shipped for
// Duplicant, Angel of Serenity, Chrome Mox, Bag of Holding,
// Ossification) plus ordinary primitives. See the doc comment on
// valakut_exploration.go for the full accounting; #1218's actual new
// primitive is The Ozolith's counters-at-departure LKI, which this
// card does not touch.
//
// The trigger is Bag of Holding's exile trigger with ONE difference:
// "you may" here, unconditional there — Optional wraps the same
// AppliesTo shape (bag_of_holding.go). This one reads the discarded
// card off item.Trigger.Event.CardID at resolution (ADR 0041 P9)
// rather than a Build-time capture, since a discard names exactly
// one card. The resolution body itself, exileFromGraveyardIfStillThere,
// is shared verbatim (helpers.go) rather than copied — the two were
// an exact duplicate before that extraction.
//
// The third ability is what Bag of Holding and its siblings did not
// need: a CHOICE among the exiled-with pile rather than "all of them"
// or "the newest one". game.ChooseCardsPrompt already generalizes
// "choose N from a computed pool" (the discard prompt, the search
// prompt, the untap-choice prompt) — b27ExiledWith's own result
// slots in as the pool with no new plumbing, Min 0 so activating with
// nothing exiled just does nothing (CR 602.2b: the ability is a
// legal activation either way, it simply has no legal choice to
// offer).
//
// No simplification.
const CurrencyConverterOracle = "981298e6-ddee-49c0-9377-f47f019b4138"

// currencyConverterExileLabel is the stack label the discard trigger
// carries. b27ExiledWith keys the "exiled with this artifact" record
// on it, so the trigger and the third ability must agree.
const currencyConverterExileLabel = "Currency Converter — exile that card from your graveyard"

func init() {
	effects.Register(effects.Spec{
		OracleID:     CurrencyConverterOracle,
		Name:         "Currency Converter",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.OptionalAboutIt(game.TriggeredAbility{
				Watches: []game.EventKind{game.EventDiscardCard},
				AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
					return effects.DiscardedByYou(ev, source)
				},
				Key:     currencyConverterExileLabel,
				Purpose: game.Purpose{ExilesDiscard: game.ExilesDiscardMay},
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.ExileFromGraveyardIfStillThere(g, item, item.Trigger.Event.CardID)
				},
			}, "Currency Converter — exile that card from your graveyard?"),
		},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{2}, {T}: Draw a card, then discard a card.",
				Purpose: game.Purpose{Draws: 1, Discards: 1, Answers: game.AnswerValue},
				Cost:    effects.Plus(effects.ManaCost("{2}"), effects.TapCost()),
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.B16DrawThenDiscard(g, item, 1)
				},
			},
			{
				Label:   "{T}: Put a card exiled with this artifact into its owner's graveyard. If it's a land card, create a Treasure token. If it's a nonland card, create a 2/2 black Rogue creature token.",
				Purpose: game.Purpose{Answers: game.AnswerMakesBlocker, NeedsExiledCard: true, ExiledCardForToken: true},
				Cost:    effects.TapCost(),
				Effect:  currencyConverterPutAwayAnExiledCard,
			},
		},
	})
}

// currencyConverterPutAwayAnExiledCard is the third ability's body:
// offer a choice among the cards exiled with this artifact (empty
// pool is a legal, silent no-op), then put the chosen one into its
// owner's graveyard and make the matching token off its PRINTED type
// line — read where it sits in exile, since a card off the
// battlefield has no layered characteristic.
func currencyConverterPutAwayAnExiledCard(g *game.Game, item *game.StackItem) error {
	ids := effects.B27ExiledWith(g, item.SourceCardID, currencyConverterExileLabel)
	if len(ids) == 0 {
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  item.Controller,
		Source:   item.SourceCardID,
		Question: "Currency Converter — put a card exiled with this artifact into its owner's graveyard",
		Cards:    ids,
		Min:      0,
		Max:      1,
		// #6764: the pick makes a Treasure or a 2/2 Rogue, which the bot
		// prices as the token it is (convert_pick.go).
		Destination: game.ChooseGraveyardForToken,
		ThenKey:     currencyConverterPutAway,
		LiveZone:    game.ZoneExile,
		Asked:       game.NewAskedItem(item),
	})
	return nil
}

// currencyConverterPutAway is the keyed answer to "which exiled card": it
// goes to its owner's graveyard, and the matching token follows once it has
// landed (#4253). The asking item rides the prompt as data. An on-disk key:
// never renamed, never reused.
var currencyConverterPutAway = game.RegisterChooseCardsThen("choose-cards/currency-converter-put-away", func(g *game.Game, r game.CardsChosen) error {
	if len(r.Picked) == 0 || r.Asked == nil {
		return nil
	}
	item := r.Asked
	chosen, ok := g.LookupCardForEffect(r.Picked[0])
	if !ok {
		return nil
	}
	isLand := chosen.IsLand()
	return g.PutCardsIntoGraveyardKeyedForEffect(r.Picked[:1], effects.WithN(effects.NewContext(g, item).ItemTail(currencyConverterToken), effects.BoolToInt(isLand)))
})

// currencyConverterToken creates the Treasure or Rogue after the card reaches the graveyard (#4253 slice 9).
var currencyConverterToken = effects.CardTail("currency-converter/token-for-graveyarded-card", func(ctx *effects.Context, o game.TailOutcome) error {
	g, item, landed, isLand := ctx.Game, ctx.Item, len(o.IDs) == 1, o.Tail.N == 1

	if !landed {
		return nil
	}
	// One token, a Treasure or a Rogue: one instruction.
	template := effects.TokenCard("2/2 black Rogue")
	if isLand {
		template = effects.TreasureToken()
	}
	return effects.CreateToken{Controller: item.Controller, Template: template, N: 1}.Apply(effects.NewContext(g, item))
})
