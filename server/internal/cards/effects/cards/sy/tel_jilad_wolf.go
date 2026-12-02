package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Tel-Jilad Wolf — Creature — Wolf {2}{G}, 2/2 (Darksteel, S82 OLD gap batch d068,
// #5605):
//
//	"Whenever this creature becomes blocked by an artifact creature, this creature
//	 gets +3/+3 until end of turn."
//
// Basalt Golem's "becomes blocked by a creature" (the block pair names the Wolf as
// the attacker) narrowed to an artifact creature as it stands now, one trigger for
// each artifact creature that blocks (CR 509.3d), so two of them give +6/+6. The pump
// is Benalish Veteran's, on this very permanent.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e1fcab73-8a23-43ae-9d8b-9601ffa8663e",
		Name:         "Tel-Jilad Wolf",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBlock, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return ev.Target == source.InstanceID &&
					effects.S82OldB810BlockPairFoe(ev, source, g, func(foe game.Card) bool { return foe.IsArtifact() })
			}, "Tel-Jilad Wolf — it gets +3/+3 until end of turn",
				effects.ThisGetsUntilEndOfTurn(3, 3, "Tel-Jilad Wolf — +3/+3")),
		},
	})
}
