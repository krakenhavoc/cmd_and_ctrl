package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mana Max, Afterburner — Legendary Creature — Human Survivor Pilot {3}{R},
// 4/4 (Unknown Event playtest, gap7 f062, #6479):
//
//	"At the beginning of each player's end step, Mana Max deals damage to that
//	 player equal to the number of untapped lands they control.
//	 Whenever a player loses one or more unspent mana, each of that player's
//	 opponents creates a Treasure token."
//
// The first ability is Citadel of Pain's, over the active player's lands as the
// trigger resolves (CR 608.2h). The second watches the engine's pool-emptied
// event, which carries the pool's owner and the number of mana actually lost
// (mana kept by Upwelling or converted by Kruphix is not lost, and a pool that
// held none says nothing), so it fires once per player per sweep however much was
// lost. "That player's opponents" are read from that player's seat, so the
// controller of Mana Max gets a Treasure when an opponent loses mana, and an
// opponent when the controller does, each under their own control.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "10c2584a-17b2-457c-aca6-e7b6f9d7a6e4",
		Name:         "Mana Max, Afterburner",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBeginEndStep, effects.AnyPlayer, "Mana Max, Afterburner — it deals damage to that player equal to the number of untapped lands they control",
				effects.DamageToThatPlayerPerUntappedLand),
			effects.On(game.EventManaPoolEmptied, func(ev game.Event, _ *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return ev.Amount > 0
			}, "Mana Max, Afterburner — each of that player's opponents creates a Treasure token",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, opp := range effects.OpponentsInTurnOrder(g, item.Trigger.Event.Actor) {
						if err := (effects.CreateToken{Controller: opp, Template: effects.TreasureToken(), N: 1}).Apply(ctx); err != nil {
							return err
						}
					}
					return nil
				}),
		},
	})
}
