package cardsp

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Pendelhaven Elder — Creature — Elf Shaman {1}{G}, 1/1 (Time Spiral, #5596):
//
//	"{T}: Each 1/1 creature you control gets +1/+2 until end of turn."
//
// The creatures that are 1/1 as the ability resolves (through the layers, the
// Elder included) are the ones pumped (CR 611.2c), so a creature that grows or
// shrinks to 1/1 afterwards is not. {T} keeps a summoning-sick Elder from using
// it (CR 302.6).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "867379cb-a084-4c84-97ee-557fb60814cd",
		Name:         "Pendelhaven Elder",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Each 1/1 creature you control gets +1/+2 until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerPump},
			Cost:    effects.TapCost(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.BoostUntilEOT{
					Match: effects.And(effects.Creature(), effects.YouControl(), func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
						return c.CurrentPower() == 1 && c.CurrentToughness() == 1
					}),
					Power: 1, Toughness: 2,
					Label: "Pendelhaven Elder — +1/+2 until end of turn",
				}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
