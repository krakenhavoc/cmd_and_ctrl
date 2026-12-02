package cardskr

import (
	"strconv"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lich's Tomb — Artifact {4} (Darksteel, S82 OLD gap batch d065, #5605):
//
//	"You don't lose the game for having 0 or less life.
//	 Whenever you lose life, sacrifice a permanent for each 1 life you lost.
//	 (Damage causes loss of life.)"
//
// Lich's gate (ADR 0057, LossLife): poison, an empty library and "you lose the
// game" still end it. The trigger reads the life lost off the event the way
// Vilis does (S22PlayerLostLife, so damage that cost no life does not count) and
// asks the controller for that many sacrifices of any permanent, the Tomb itself
// included, stopping when they have none left (CR 701.21a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "600b9ab8-36dc-4f02-b48c-091348d132ac",
		Name:         "Lich's Tomb",
		Completeness: effects.CompletenessFull,
		GameEndGates: []game.GameEndGate{{Scope: game.GateYou, CantLose: true, Causes: []game.LossCause{game.LossLife}}},
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventChangeLife, game.EventDealDamage},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				lost, ok := effects.S22PlayerLostLife(ev, source.Controller, g)
				return ok && lost > 0
			},
			Build: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
				lost, _ := effects.S22PlayerLostLife(ev, source.Controller, g)
				item := game.NewTriggeredItem(source, "Lich's Tomb — sacrifice "+strconv.Itoa(lost)+" permanents")
				item.Params.Amount = lost
				return item
			},
			Effect: func(g *game.Game, item *game.StackItem) error {
				n := item.Params.Amount
				if n <= 0 {
					return nil
				}
				g.PlayerSacrificesNForEffect(item.SourceCardID, item.Controller, effects.SacrificeSpec("a permanent"),
					"Lich's Tomb — sacrifice a permanent", n)
				return nil
			},
		}},
	})
}
