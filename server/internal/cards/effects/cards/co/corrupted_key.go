package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Corrupted Key — Artifact — Key {B} (Mystery Booster 2 playtest, S82 gap7
// f037, #6479):
//
//	"As long as Corrupted Key is tapped, creatures you control have menace and
//	 deathtouch."
//
// One layer-6 grant of two keywords to every creature its controller controls,
// gated on the Key's own tapped state (Guardian Beast's gate, read live).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9f5b9547-a1e7-4348-a3e8-860c2db264cc",
		Name:         "Corrupted Key",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.B16GrantKeywords(func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return source != nil && source.Tapped && target.IsCreature() && target.Controller == source.Controller
			}, "menace", "deathtouch"),
		},
	})
}
