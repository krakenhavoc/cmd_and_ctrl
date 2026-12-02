package cardsj

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Kobold Warcaller — Creature — Kobold {R}, 1/1 (Alchemy: Baldur's Gate,
// S82 GAP7 f114, #6479):
//
//	"{T}: Choose a creature card in your hand. It perpetually gains
//	 haste."
//
// A choice, not a target: the controller picks one creature card in
// their hand as the ability resolves, and the pick stays hidden. The
// keyword is the card's own from then on (Card.PerpetualKeywords, ADR
// 0099 amendment 2026-11-24), so it has haste when it is cast later. A
// hand with no creature card asks nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0692f571-4031-4b4e-b812-01aa1e047645",
		Name:         "Kobold Warcaller",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Choose a creature card in your hand. It perpetually gains haste.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    game.AbilityCost{Tap: true},
			Effect:  koboldWarcallerChoose,
		}},
	})
}

func koboldWarcallerChoose(g *game.Game, item *game.StackItem) error {
	var creatures []uuid.UUID
	if p := g.PlayerByIDForEffect(item.Controller); p != nil && p.Hand != nil {
		for _, c := range p.Hand.Cards {
			if c.IsCreature() {
				creatures = append(creatures, c.InstanceID)
			}
		}
	}
	if len(creatures) == 0 {
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:    item.Controller,
		FromPlayer: item.Controller,
		Source:     item.SourceCardID,
		Question:   "Kobold Warcaller — choose a creature card in your hand to perpetually gain haste",
		Cards:      creatures,
		Min:        1,
		Max:        1,
		ThenKey:    koboldWarcallerChosen,
		LiveZone:   game.ZoneHand,
	})
	return nil
}

// koboldWarcallerChosen gives the picked card haste perpetually. An
// on-disk key: never renamed, never reused.
var koboldWarcallerChosen = game.RegisterChooseCardsThen("choose-cards/kobold-warcaller-haste", func(g *game.Game, r game.CardsChosen) error {
	if len(r.Picked) == 0 {
		return nil
	}
	return g.GainKeywordPerpetuallyForEffect(r.Picked[0], "haste")
})
