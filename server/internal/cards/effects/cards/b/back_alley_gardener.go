package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Back-Alley Gardener — Creature — Elf Druid {R}{G}{W}, 3/4 (Alchemy:
// Streets of New Capenna, S82 GAP7 batch f111, #6479):
//
//	"Alliance — Whenever one or more other creatures enter the battlefield
//	 under your control, seek a land card, then put it onto the
//	 battlefield tapped. This ability triggers only once each turn."
//
// One trigger per batch of entries (CR 603.2c), spent for the turn when it
// is put on the stack. The land is sought and put straight from the
// library onto the battlefield tapped (seek.go, seam S7-03), never passing
// through a search or a shuffle.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5049be68-d196-4b39-97c5-9b4208c2a1fa",
		Name:         "Back-Alley Gardener",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Lands: 1},
		Triggered: []game.TriggeredAbility{
			effects.TriggersOnlyOnceEachTurn(effects.OncePerBatch(effects.WheneverAnotherCreatureEntersUnderYourControl(
				"Back-Alley Gardener — seek a land card and put it onto the battlefield tapped",
				effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					return effects.S82F111SeekOnto(ctx, func(c game.Card) bool { return c.IsLand() }, 1, game.ZoneEntryOptions{Tapped: true})
				}))))),
		},
	})
}
