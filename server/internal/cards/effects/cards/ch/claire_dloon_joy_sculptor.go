package cardsch

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Claire D'Loon, Joy Sculptor — Legendary Creature — Human Performer {W}{U},
// 2/3 (Unfinity, S82 GAP7 f177, #6479):
//
//	"When Claire D'Loon, Joy Sculptor enters, for the rest of the game,
//	 tokens you own become cards that are still tokens. (They continue to
//	 exist after they leave the battlefield.)
//	 {1}{W}{U}, {T}: You may put a token from your graveyard or hand onto the
//	 battlefield."
//
// The enters trigger sets Player.TokensAreCards (game/token_card_owner.go):
// from then on the CR 704.5d state check makes one of your tokens in any
// other zone a token card (S7-11, game/token_card.go) instead of removing it,
// so it stays in the graveyard, a hand or a library as a card that is a token
// again the moment it is on the battlefield. Tokens that had already ceased
// to exist stay gone. The activated ability offers the token cards in your
// graveyard and hand together, one pick or none, and puts it onto the
// battlefield from whichever zone holds it when you answer.
func init() {
	const name = "Claire D'Loon, Joy Sculptor"
	effects.Register(effects.Spec{
		OracleID:     "0705575a-1e25-40ec-af31-4795433c0cb1",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters(name+" — for the rest of the game, tokens you own become cards that are still tokens",
				func(g *game.Game, item *game.StackItem) error {
					g.SetTokensAreCardsForEffect(item.Controller)
					return nil
				}),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{W}{U}, {T}: You may put a token from your graveyard or hand onto the battlefield.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{1}{W}{U}"), effects.TapCost()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				p := g.PlayerByIDForEffect(item.Controller)
				if p == nil {
					return nil
				}
				var ids []uuid.UUID
				for _, z := range []*game.Zone{p.Graveyard, p.Hand} {
					if z == nil {
						continue
					}
					for _, c := range z.Cards {
						if c.TokenCard && c.Owner == p.ID {
							ids = append(ids, c.InstanceID)
						}
					}
				}
				if len(ids) == 0 {
					return nil
				}
				g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
					Chooser:     item.Controller,
					Source:      item.SourceCardID,
					Question:    name + " — you may put a token from your graveyard or hand onto the battlefield",
					Destination: game.ChooseOntoBattlefield, // #8329
					Cards:       ids,
					Min:         0,
					Max:         1,
					ThenKey:     claireDLoonTokenPicked,
				})
				return nil
			},
		}},
	})
}

// claireDLoonTokenPicked puts the picked token card onto the battlefield from
// the zone that holds it now. An on-disk key: never renamed, never reused.
var claireDLoonTokenPicked = game.RegisterChooseCardsThen("choose-cards/claire-dloon-token-from-graveyard-or-hand", func(g *game.Game, r game.CardsChosen) error {
	if len(r.Picked) == 0 {
		return nil
	}
	id := r.Picked[0]
	z := g.FindCardZoneForEffect(id)
	if z == nil {
		return nil
	}
	switch z.Kind {
	case game.ZoneHand:
		return g.PutFromHandOntoBattlefieldKeyedForEffect(id, game.HandEntryOptions{Controller: r.Chooser}, game.KeyedTail{})
	case game.ZoneGraveyard:
		return g.ReturnFromGraveyardToBattlefieldKeyedForEffect(id, r.Chooser, false, game.KeyedTail{})
	}
	return nil
})
