package cardskr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Land Equilibrium — Enchantment {2}{U}{U} (Legends):
//
//	"If an opponent who controls at least as many lands as you do would
//	put a land onto the battlefield, that player instead puts that land
//	onto the battlefield then sacrifices a land of their choice."
//
// A replacement effect (CR 614.1a), not a trigger: the modified event is
// the entry followed at once by the sacrifice (CR 614.6), so nobody can
// respond between the two. The replacement declares the sacrifice on the
// entry event (SacrificeLandAfterReplacedEntryForEffect, ADR 0170
// amendment 2026-11-30), and the engine asks that player for a land as
// soon as the entering land has landed; the land just put onto the
// battlefield is a legal choice.
//
// "Put a land onto the battlefield" covers playing a land (CR 305.1: the
// player "simply puts the land onto the battlefield") and creating a land
// token (CR 701.7a). "That player" is the player the land would enter
// under. The land count is read as the event would happen, before the
// land arrives: the opponent's lands against Land Equilibrium's
// controller's, so an opponent with fewer lands puts theirs down freely.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a3711453-b17d-4b1c-b726-9b41f36d07ab",
		Name:         "Land Equilibrium",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{{
			Watches: []game.EventKind{game.EventZoneMove},
			AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
				player, ok := landEquilibriumPutter(ev, g)
				if !ok || !g.IsOpponent(src.Controller, player) {
					return false
				}
				return effects.GapB217LandsControlledBy(g, player) >= effects.GapB217LandsControlledBy(g, src.Controller)
			},
			Replace: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) error {
				player, ok := landEquilibriumPutter(ev, g)
				if !ok {
					return nil
				}
				return g.SacrificeLandAfterReplacedEntryForEffect(ev, src.InstanceID, player)
			},
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
				return src.Controller
			},
			Label: "Land Equilibrium: enters, then sacrifice a land",
		}},
	})
}

// landEquilibriumPutter is the player putting a land onto the battlefield
// in ev, the player it would enter under, and false when ev is not a land
// entering the battlefield.
func landEquilibriumPutter(ev *game.ReplacementEvent, g *game.Game) (uuid.UUID, bool) {
	if ev.Kind != game.RepEventMove || ev.NewZone != game.ZoneBattlefield {
		return uuid.Nil, false
	}
	entering, ok := g.LookupCardForEffect(ev.CardID)
	if !ok || !entering.IsLand() {
		return uuid.Nil, false
	}
	player := ev.Actor
	if player == uuid.Nil {
		player = entering.Controller
	}
	return player, player != uuid.Nil
}
