package cardsp

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Pain Magnification — Enchantment {1}{B}{R} (Dissension, S82 gap batch d073,
// #5598):
//
//	"Whenever an opponent is dealt 3 or more damage by a single source, that
//	 player discards a card."
//
// One trigger per damage event: the engine writes one event for each source
// and recipient, so "a single source" is one event of 3 or more to an opponent
// of the enchantment's controller (War Elemental's reading), combat or not.
// Two sources of 2 each do nothing, and damage that was prevented was never
// dealt. The damaged player chooses the card (Banshee of the Dread Choir's
// DiscardOne).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "659c749d-2852-4cce-9eba-7ea962f7af6d",
		Name:         "Pain Magnification",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventDealDamage, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.Kind != game.EventDealDamage || ev.Amount < 3 || ev.Target == uuid.Nil || !g.IsOpponent(source.Controller, ev.Target) {
					return false
				}
				return g.PlayerByIDForEffect(ev.Target) != nil
			}, "Pain Magnification — that player discards a card", effects.ThatPlayerDiscardsACard),
		},
	})
}
