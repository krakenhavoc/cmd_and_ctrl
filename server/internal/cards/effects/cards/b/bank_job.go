package cardsb

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Bank Job — Enchantment {1}{B}{R} (Alchemy: New Capenna, S82 GAP7
// f099, #6479):
//
//	"At the beginning of your upkeep, exile the bottom creature card of your
//	 library. You may cast that card this turn. At the beginning of the next
//	 end step, if that card is still exiled, put it into your graveyard and
//	 create a Treasure token."
//
// The bottom creature card is the creature card nearest the bottom of the
// controller's library (none, no exile). It is exiled face up with a cast-only
// permission that ends with the turn. The delayed trigger is made as the ability
// resolves (CR 603.7): at the next end step, if the card is still in exile it
// goes to its owner's graveyard and its controller creates a Treasure; a card
// cast (or otherwise gone) makes neither.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c38d4731-8c7c-4356-93c6-a63c2c3be975",
		Name:         "Bank Job",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Bank Job — exile the bottom creature card of your library; you may cast it this turn; at the next end step, if it's still exiled, put it into your graveyard and create a Treasure token",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					p := g.PlayerByIDForEffect(item.Controller)
					if p == nil {
						return nil
					}
					id := uuid.Nil
					for _, c := range p.Library.Cards { // index 0 is the bottom
						if c.IsCreature() {
							id = c.InstanceID
							break
						}
					}
					if id == uuid.Nil {
						return nil
					}
					perm := game.CastPermission{
						Player:     item.Controller,
						CastOnly:   true,
						Duration:   g.UntilEndOfTurnDuration(),
						Source:     item.SourceCardID,
						SourceName: "Bank Job",
						Label:      "Bank Job — cast the exiled card this turn",
					}
					if err := g.ExileCardWithPermissionForEffect(id, perm); err != nil {
						return err
					}
					return effects.ScheduleDelayedTrigger{
						Label: "Bank Job — if the card is still exiled, put it into your graveyard and create a Treasure token",
						Cards: []uuid.UUID{id},
						Body:  bankJobEnd,
					}.Apply(ctx)
				}),
		},
	})
}

// bankJobEnd is the delayed half: a card still in exile goes to the graveyard
// and a Treasure is made; one that left exile does neither. An on-disk key:
// never renamed, never reused.
var bankJobEnd = game.SimpleDelayedBody("exile/bank-job-end", func(g *game.Game, item *game.StackItem) error {
	var left []uuid.UUID
	for _, t := range item.Targets {
		if t.Kind != game.TargetCard {
			continue
		}
		if z := g.FindCardZoneForEffect(t.ID); z != nil && z.Kind == game.ZoneExile {
			left = append(left, t.ID)
		}
	}
	if len(left) == 0 {
		return nil
	}
	if err := g.PutCardsIntoGraveyardKeyedForEffect(left, game.KeyedTail{}); err != nil {
		return err
	}
	return effects.CreateToken{Controller: item.Controller, Template: effects.TreasureToken(), N: 1}.Apply(effects.NewContext(g, item))
})
