package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Takenuma — Plane — Kamigawa (Planechase Anthology):
//
//	"Whenever a creature leaves the battlefield, its controller draws a
//	 card.
//	 Whenever chaos ensues, return target creature you control to its
//	 owner's hand."
//
// The leaves-the-battlefield trigger reads the creature as it last existed
// (CR 603.10a) and draws for the player who controlled it as it left.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "de53c948-b371-4f79-a965-33c44d0b44de",
		Name:         "Takenuma",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventLTB, func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.Kind != game.EventLTB {
					return false
				}
				c, ok := g.LookupCardForEffect(ev.CardID)
				return ok && effects.LeftAsType(ev, c, "creature")
			}, "Takenuma — its controller draws a card",
				func(g *game.Game, item *game.StackItem) error {
					ev := item.Trigger.Event
					c, ok := g.LookupCardForEffect(ev.CardID)
					if !ok {
						return nil
					}
					return effects.DrawCards{Player: effects.LeftUnderControlOf(ev, c), N: 1}.Apply(effects.NewContext(g, item))
				}),
			effects.Targeting(effects.WheneverChaosEnsues("Takenuma — return target creature you control to its owner's hand", effects.BounceTheTargetToHand),
				effects.TargetCreature("target creature you control", effects.YouControl())),
		},
	})
}
