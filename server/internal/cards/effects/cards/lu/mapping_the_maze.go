package cardslu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mapping the Maze — Instant {1}{U} (Alchemy: Murders at Karlov Manor, S82
// GAP8 g005, #6479):
//
//	"Choose an instant or sorcery card in your hand or graveyard. That card
//	 perpetually incorporates {U} and gains "When you cast this spell, draw a
//	 card." Then return a multicolored instant or sorcery card from your
//	 graveyard to your hand."
//
// Both are choices, not targets, made as the spell resolves. Incorporate is
// S8-01's: a red card that incorporates {U} is blue and red, so a card chosen
// in the graveyard can be the one returned. The gained ability is a bundle
// this card registers (ADR 0093), read from the card's perpetual grants while
// it is a spell. The return is not optional; with no multicolored instant or
// sorcery card in the graveyard nothing is returned.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "75d9c775-bf04-4690-923c-c99a3fbbca32",
		Name:         "Mapping the Maze",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		Grants: []effects.AbilityGrant{{
			Key: mappingTheMazeGrant,
			Triggered: []game.TriggeredAbility{
				effects.WhenYouCastThisSpell("This spell — draw a card", effects.Do(effects.DrawCards{N: 1})),
			},
			Text: "When you cast this spell, draw a card.",
		}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			g, me := ctx.Game, ctx.Controller()
			ids := append(effects.Gap7F122HandCards(g, me, mappingTheMazeSpell), effects.Gap7F122ZoneCards(g, me, game.ZoneGraveyard, mappingTheMazeSpell)...)
			if len(ids) == 0 {
				return mappingTheMazeReturn(g, me, ctx.Source())
			}
			cards := make([]uuid.UUID, len(ids))
			for i, c := range ids {
				cards[i] = c.InstanceID
			}
			g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
				Chooser:    me,
				FromPlayer: me,
				Source:     ctx.Source(),
				Question:   "Mapping the Maze — choose an instant or sorcery card in your hand or graveyard",
				Cards:      cards,
				Min:        1,
				Max:        1,
				ThenKey:    mappingTheMazeChosen,
			})
			return nil
		},
	})
}

const mappingTheMazeGrant = "mapping-the-maze/cast-draw"

func mappingTheMazeSpell(c game.Card) bool { return c.IsInstant() || c.IsSorcery() }

var mappingTheMazeChosen = game.RegisterChooseCardsThen("choose-cards/mapping-the-maze-incorporate", func(g *game.Game, r game.CardsChosen) error {
	if len(r.Picked) > 0 {
		if err := g.PerpetuallyModifyForEffect(r.Picked[0], "Mapping the Maze", game.IncorporateMod("{U}"), game.GrantAbilitiesMod(mappingTheMazeGrant)); err != nil {
			return err
		}
	}
	return mappingTheMazeReturn(g, r.Chooser, r.Source)
})

// mappingTheMazeReturn is "Then return a multicolored instant or sorcery card
// from your graveyard to your hand."
func mappingTheMazeReturn(g *game.Game, player, source uuid.UUID) error {
	return effects.S82OldB117ChooseFromGraveyardToHand(g, player, source,
		"Mapping the Maze — return a multicolored instant or sorcery card from your graveyard to your hand",
		func(c game.Card) bool { return mappingTheMazeSpell(c) && len(c.EffectiveColors()) >= 2 }, 1, 1)
}
