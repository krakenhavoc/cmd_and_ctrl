package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Aisling Leprechaun — Creature — Faerie {G}, 1/1 (Legends, S82 OLD batch 878,
// #5639):
//
//	"Whenever this creature blocks or becomes blocked by a creature, that
//	 creature becomes green. (This effect lasts indefinitely.)"
//
// One trigger for each block pair that names the Leprechaun (CR 509.3b,
// 509.3d). It resolves as a layer 5 colour change on the other creature with an
// indefinite duration, which replaces its colours and never ends (CR 613.1e,
// 611.2a); a creature that has left by then is skipped.
//
// No simplification.
func init() {
	const label = "Aisling Leprechaun — that creature becomes green"
	effects.Register(effects.Spec{
		OracleID:     "5456f00c-0bef-4c14-902f-f5c14475f284",
		Name:         "Aisling Leprechaun",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.PinBlockFoe(effects.On(game.EventBlock, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.S82OldB810BlockPairFoe(ev, source, g, func(game.Card) bool { return true })
			}, label, effects.OldB878BlockPairBecomesGreen(label))),
		},
	})
}
