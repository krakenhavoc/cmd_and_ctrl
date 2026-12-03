package cardss

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Scour the Scene — Enchantment {W}{U} (Alchemy: Murders at
// Karlov Manor; S82 GAP7 batch f126, #6479):
//
//	"When Scour the Scene enters, create a 2/2 white and blue Detective
//	 creature token.
//	 Whenever you sacrifice an artifact, choose a creature card in your hand
//	 or a creature you control. It perpetually gets +1/+0."
//
// "Whenever you sacrifice an artifact" is one trigger per artifact
// sacrificed (Biotech Specialist's reading, the event fires before the zone
// move). The choice is made as the ability resolves from the creature cards
// then in hand and the creatures then on the battlefield under the
// controller's control (not a target), and the pick perpetually gets +1/+0
// (S7-04): a permanent keeps it through the layers, a card in hand takes it
// into every other zone.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6c7d857c-25cc-4970-9cbc-c05f5e40a35a",
		Name:         "Scour the Scene",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Scour the Scene — create a 2/2 white and blue Detective creature token",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("2/2 white and blue Detective"), N: 1})),
			effects.On(game.EventSacrifice, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.B12YouSacrificedAnArtifact(ev, source, g)
			}, "Scour the Scene — choose a creature card in your hand or a creature you control; it perpetually gets +1/+0", scourTheSceneChoose),
		},
	})
}

// scourTheScenePick is "It perpetually gets +1/+0", told the chosen card. An
// on-disk key.
var scourTheScenePick = game.RegisterChooseCardsThen("choose-cards/gap7-f126-scour-the-scene", func(g *game.Game, r game.CardsChosen) error {
	if len(r.Picked) == 0 {
		return nil
	}
	return g.PerpetuallyModifyForEffect(r.Picked[0], "Scour the Scene", game.ModifyPTMod(1, 0))
})

func scourTheSceneChoose(g *game.Game, item *game.StackItem) error {
	var ids []uuid.UUID
	if p := g.PlayerByIDForEffect(item.Controller); p != nil && p.Hand != nil {
		for _, c := range p.Hand.Cards {
			if c.IsCreature() {
				ids = append(ids, c.InstanceID)
			}
		}
	}
	for _, c := range g.Battlefield.Cards {
		if c.Controller == item.Controller && c.IsCreature() {
			ids = append(ids, c.InstanceID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:    item.Controller,
		FromPlayer: item.Controller,
		Source:     item.SourceCardID,
		Question:   "Scour the Scene — choose a creature card in your hand or a creature you control; it perpetually gets +1/+0",
		Cards:      ids,
		Min:        1,
		Max:        1,
		ThenKey:    scourTheScenePick,
	})
	return nil
}
