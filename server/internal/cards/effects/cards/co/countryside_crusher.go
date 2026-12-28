package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Countryside Crusher — Creature — Giant Warrior {1}{R}{R}, 3/3 (Morningtide,
// #5592):
//
//	"At the beginning of your upkeep, reveal the top card of your library. If
//	 it's a land card, put it into your graveyard and repeat this process.
//	 Whenever a land card is put into your graveyard from anywhere, put a
//	 +1/+1 counter on this creature."
//
// The upkeep trigger reveals the top card, shows it, and while it is a land
// card puts it into the graveyard and looks at the next, ending at the first
// card that is not a land or at an empty library (nothing to reveal, nothing
// to repeat). The second trigger is one per land card its controller owns that
// arrives in a graveyard from any zone, so the lands the first one binned feed
// it; its counters are put as the trigger resolves, if the Crusher is still on
// the battlefield.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1636c4d2-f699-4af7-8508-dbce2f0b7b52",
		Name:         "Countryside Crusher",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Countryside Crusher — reveal the top card; if it's a land card, put it into your graveyard and repeat",
				func(g *game.Game, item *game.StackItem) error {
					for {
						revealed := g.RevealTopOfLibraryForEffect(item.Controller, item.SourceCardID, 1, "Countryside Crusher — reveal the top card of your library")
						if len(revealed) == 0 {
							return nil
						}
						c, ok := g.LookupCardForEffect(revealed[0])
						if !ok || !c.IsLand() {
							return nil
						}
						if err := g.PutIntoGraveyardForEffect(revealed[0]); err != nil {
							return err
						}
					}
				}),
			effects.GraveyardMovesOnly(effects.OnAny([]game.EventKind{game.EventZoneMove, game.EventMill, game.EventDiscardCard}, effects.OldD056LandCardPutIntoYourGraveyard,
				"Countryside Crusher — put a +1/+1 counter on this creature", effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1}))),
		},
	})
}
