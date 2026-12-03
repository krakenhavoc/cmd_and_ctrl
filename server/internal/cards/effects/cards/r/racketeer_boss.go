package cardsr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Racketeer Boss — Creature — Cat Warrior {R}{G}, 3/2 (Alchemy: Streets of New
// Capenna, S82 GAP7 f129, #6479):
//
//	"When Racketeer Boss enters, choose up to two creature and/or planeswalker
//	 cards in your hand. They perpetually gain 'When you cast this spell,
//	 create a Treasure token and this spell perpetually loses this ability.'"
//
// The pick is a choice (up to two, hidden from the table). The gained ability
// is a bundle this card registers (ADR 0093), granted perpetually (S7-04): a
// spell on the stack has no layer pass, so the cast trigger comes from the
// card's perpetual grants (game.perpetualFromStackTriggersOf) and resolves
// above the spell, even if it is countered. "Perpetually loses this ability"
// takes that one grant off the card's record, so the Treasure is made once
// however many times the card is cast, and a card that gained the ability
// twice keeps the second.
//
// No simplification.
func init() {
	const key = "racketeer-boss/cast-treasure"
	then := game.RegisterChooseCardsThen("choose-cards/racketeer-boss-grant", func(g *game.Game, r game.CardsChosen) error {
		for _, id := range r.Picked {
			if err := g.PerpetuallyModifyForEffect(id, "Racketeer Boss", game.GrantAbilitiesMod(key)); err != nil {
				return err
			}
		}
		return nil
	})
	effects.Register(effects.Spec{
		OracleID:     "9001630f-e6ed-4a27-9736-615dd98f849b",
		Name:         "Racketeer Boss",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: key,
			Triggered: []game.TriggeredAbility{
				effects.WhenYouCastThisSpell("This spell — create a Treasure token and this spell perpetually loses this ability",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						if err := (effects.CreateToken{Template: effects.TreasureToken(), N: 1}).Apply(ctx); err != nil {
							return err
						}
						g.PerpetuallyRemoveGrantForEffect(item.SourceCardID, key)
						return nil
					}),
			},
			Text: "When you cast this spell, create a Treasure token and this spell perpetually loses this ability.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Racketeer Boss — choose up to two creature and/or planeswalker cards in your hand; they perpetually gain a cast trigger that makes a Treasure",
				func(g *game.Game, item *game.StackItem) error {
					var ids []uuid.UUID
					if p := g.PlayerByIDForEffect(item.Controller); p != nil && p.Hand != nil {
						for _, c := range p.Hand.Cards {
							if c.IsCreature() || c.IsPlaneswalker() {
								ids = append(ids, c.InstanceID)
							}
						}
					}
					if len(ids) == 0 {
						return nil
					}
					g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
						Chooser:    item.Controller,
						FromPlayer: item.Controller,
						Source:     item.SourceCardID,
						Question:   "Racketeer Boss — choose up to two creature and/or planeswalker cards in your hand",
						Cards:      ids,
						Min:        0,
						Max:        2,
						ThenKey:    then,
						LiveZone:   game.ZoneHand,
					})
					return nil
				}),
		},
	})
}
