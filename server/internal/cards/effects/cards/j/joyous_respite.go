package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Joyous Respite — Sorcery — Arcane {3}{G} (Champions of Kamigawa, #5603):
//
//	"You gain 1 life for each land you control."
//
// Bountiful Harvest's text: the lands are counted as the spell resolves (CR
// 608.2h), yours only.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8dbc1563-63b0-4a13-9fcc-bcd592015189",
		Name:         "Joyous Respite",
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.GainLife{Amount: effects.CountYouControl(ctx, effects.Land())}.Apply(ctx)
		},
	})
}
