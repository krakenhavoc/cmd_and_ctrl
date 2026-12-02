package cardsb

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Barren Glory — Enchantment {4}{W}{W} (Future Sight, S82, #5594):
//
//	"At the beginning of your upkeep, if you control no permanents other than
//	 this enchantment and have no cards in hand, you win the game."
//
// An intervening "if" (CR 603.4) read when the upkeep begins and again as the
// ability resolves (Battle of Wits' shape): every permanent the controller
// controls but the Glory itself, and the hand.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e0523435-bf0b-4568-879c-cb5dce5e0bc1",
		Name:         "Barren Glory",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBeginUpkeep, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return ev.Actor == source.Controller && oldD086BarrenGloryHolds(g, source.Controller, source.InstanceID)
			}, "Barren Glory — if you control no other permanents and have no cards in hand, you win the game",
				func(g *game.Game, item *game.StackItem) error {
					if !oldD086BarrenGloryHolds(g, item.Controller, item.SourceCardID) {
						return nil
					}
					return effects.WinTheGame{Player: item.Controller}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

func oldD086BarrenGloryHolds(g *game.Game, you, self uuid.UUID) bool {
	p := g.PlayerByIDForEffect(you)
	if p == nil || p.Eliminated || p.Hand == nil || len(p.Hand.Cards) > 0 {
		return false
	}
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == you && c.InstanceID != self {
			return false
		}
	}
	return true
}
