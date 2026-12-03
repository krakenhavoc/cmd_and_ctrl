package cardsh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Holographic Double — Creature — Illusion {U}, 1/1 (Alchemy: Neon
// Dynasty; S82 GAP7 batch f186, #6479):
//
//	"{U}, Exile Holographic Double from your hand: Choose a creature card
//	 in your hand. Conjure a duplicate of it into your hand."
//
// The ability works only from the hand (CR 113.6b is the printed zone) and
// its cost exiles the Double itself, so the Double is never the chosen
// card. The choice is made as the ability resolves, from the creature
// cards then in hand (none: nothing happens); the duplicate (S7-13) is the
// chosen card's printed card and perpetual changes, owned by the player
// and put into their hand.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bca4c3f2-f723-474a-94d8-c3aaa37518b9",
		Name:         "Holographic Double",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{U}, Exile Holographic Double from your hand: Choose a creature card in your hand. Conjure a duplicate of it into your hand.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{U}"), effects.ExileThis()),
			Zones:   []game.ZoneKind{game.ZoneHand},
			Effect:  holographicDoubleResolve,
		}},
	})
}

// holographicDoubleChosen is "Conjure a duplicate of it into your hand",
// told the chosen creature card. An on-disk key.
var holographicDoubleChosen = game.RegisterChooseCardsThen("choose-cards/s82-gap7-f186-holographic-double", func(g *game.Game, r game.CardsChosen) error {
	if len(r.Picked) == 0 {
		return nil
	}
	_, err := g.ConjureDuplicateForEffect(game.ConjureSpec{Player: r.Chooser, Source: r.Source, Zone: game.ZoneHand}, r.Picked[0])
	return err
})

func holographicDoubleResolve(g *game.Game, item *game.StackItem) error {
	var ids []uuid.UUID
	if p := g.PlayerByIDForEffect(item.Controller); p != nil && p.Hand != nil {
		for _, c := range p.Hand.Cards {
			if c.IsCreature() {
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
		Question:   "Holographic Double — choose a creature card in your hand to conjure a duplicate of",
		Cards:      ids,
		Min:        1,
		Max:        1,
		ThenKey:    holographicDoubleChosen,
		LiveZone:   game.ZoneHand,
	})
	return nil
}
