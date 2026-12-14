package cardsgr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gutmorn, Pactbound Servant — Legendary Creature — Demon {2}{B}, 1/3
// (Alchemy: Innistrad; S82 GAP8 batch g062, seam S8-34, #6479):
//
//	"Flying, deathtouch
//	 When Gutmorn enters, each player discards a nonland card.
//	 Whenever a player discards a card during your turn, they choose another
//	 player. That player conjures a duplicate of that card into their hand.
//	 It perpetually gains prismatic."
//
// The enters trigger asks every player with a nonland card in hand to
// choose one (a keyed choose-cards run in APNAP order, each choice made
// before any card is discarded, CR 101.4), then each chosen card is
// discarded through the one discard path. A hand with no nonland card
// discards nothing.
//
// The discard trigger fires once per card discarded while it is the
// controller's turn, by any player for any reason. As it resolves, the
// player who discarded chooses another player; that player conjures a
// duplicate (S7-13) of the discarded card into their own hand, with
// prismatic (S8-34).
func init() {
	effects.Register(effects.Spec{
		OracleID:        "9163a809-bab8-4807-9be8-eff836988228",
		Name:            "Gutmorn, Pactbound Servant",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "deathtouch"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Gutmorn — each player discards a nonland card", gutmornEachPlayerDiscardsANonlandCard),
			effects.On(game.EventDiscardCard, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return ev.Actor != uuid.Nil && ev.CardID != uuid.Nil && effects.IsYourTurn(g, source.Controller)
			}, "Gutmorn — the discarding player chooses another player, who conjures a duplicate of the discarded card",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					ev := ctx.Trigger().Event
					return effects.ChoosePlayer{
						Chooser:  ev.Actor,
						Except:   []uuid.UUID{ev.Actor},
						Question: "Gutmorn — choose another player; they conjure a duplicate of the card you discarded",
						Purpose:  game.ControlForBenefit,
						ThenKey:  gutmornChosenConjures,
						Carry:    []uuid.UUID{ev.CardID},
					}.Apply(ctx)
				}),
		},
	})
}

// gutmornEachPlayerDiscardsANonlandCard asks every player with a nonland
// card in hand to choose one, then discards them.
func gutmornEachPlayerDiscardsANonlandCard(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	players := effects.ApnapOrder(g, effects.TablePlayers(ctx))
	var legs []game.ChooseCardsPrompt
	for _, id := range players {
		var nonland []uuid.UUID
		for _, cid := range effects.HandCardIDs(g, id) {
			if c, ok := g.LookupCardForEffect(cid); ok && !c.IsLand() {
				nonland = append(nonland, cid)
			}
		}
		if len(nonland) == 0 {
			continue
		}
		legs = append(legs, game.ChooseCardsPrompt{
			Chooser: id, FromPlayer: id, Source: ctx.Source(),
			Question: "Gutmorn — discard a nonland card",
			Cards:    nonland, Min: 1, Max: 1,
		})
	}
	_, err := g.ChooseCardsRunThenKeyedForEffect(legs, gutmornDiscardTheChosen, ctx.Source(), ctx.RunData(players))
	return err
}

// gutmornDiscardTheChosen discards each player's chosen card. An on-disk
// key.
var gutmornDiscardTheChosen = effects.RunThen("prompt-run/s82-gap8-g062-gutmorn-discard", func(ctx *effects.Context, r game.RunDone) error {
	picks := r.Picks()
	for _, id := range r.Carry {
		chosen := picks.By(id)
		if len(chosen) == 0 {
			continue
		}
		if err := ctx.Game.DiscardCardsKeyedForEffect(id, chosen, ctx.Source(), game.KeyedTail{}); err != nil {
			return err
		}
	}
	return nil
})

// gutmornChosenConjures is "That player conjures a duplicate of that card
// into their hand. It perpetually gains prismatic." The discarded card is
// the carry's last ID. An on-disk key.
var gutmornChosenConjures = effects.ChoosePlayerThen("option-pick/s82-gap8-g062-gutmorn-chosen-conjures", func(ctx *effects.Context, chosen uuid.UUID, carry []uuid.UUID) error {
	if chosen == uuid.Nil || len(carry) == 0 {
		return nil
	}
	_, err := effects.ConjureDuplicatesWithPrismatic(ctx, chosen, game.ZoneHand, carry[len(carry)-1])
	return err
})
