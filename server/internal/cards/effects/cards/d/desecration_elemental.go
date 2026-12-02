package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Desecration Elemental — Creature — Elemental {3}{B}, 8/8 (Fifth Dawn,
// #5604):
//
//	"Fear
//	 Whenever a player casts a spell, sacrifice a creature."
//
// Any player's cast triggers it; its controller sacrifices a creature of
// their choice, which may be the Elemental. With no creature there is
// nothing to sacrifice.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "38ff7aa1-e2cb-450d-a18f-45841f9f9337",
		Name:            "Desecration Elemental",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"fear"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, func(ev game.Event, _ *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return ev.Kind == game.EventCast
			}, "Desecration Elemental — sacrifice a creature", desecrationElementalSacrifice),
		},
	})
}

func desecrationElementalSacrifice(g *game.Game, item *game.StackItem) error {
	candidates := effects.PermanentsControlledByMatching(g, item.Controller, effects.Creature())
	if len(candidates) == 0 {
		return nil
	}
	return effects.SacrificeChoice{
		Player:     item.Controller,
		Candidates: candidates,
		Question:   "Desecration Elemental — sacrifice a creature",
	}.Apply(effects.NewContext(g, item))
}
