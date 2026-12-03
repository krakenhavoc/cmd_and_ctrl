package cardskr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Krark's Other Thumb — Legendary Artifact {2} (Unstable, S82 gap7 batch
// f022):
//
//	"If you would roll a die, instead roll two of those dice and ignore one
//	 of those results."
//
// A replacement on the dice roll's window (CR 614.1a, game.RepEventRollDice)
// for every roll its controller makes. For each die it would roll, one more
// is rolled and its controller chooses one result to ignore once they are
// rolled, through the same keyed question Squid Fire Knight's shield asks
// (RollOneMoreAndIgnoreOne, once per die). Rolling three dice rolls six and
// ignores three; whichever way the dice are paired, any three of the six may
// be the ones ignored. An ignored roll never happened (CR 706.6).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "20a65583-0ce2-439b-9bce-54f30385e559",
		Name:         "Krark's Other Thumb",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{{
			Watches: []game.EventKind{game.EventRollDie},
			AppliesTo: func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) bool {
				return ev.Kind == game.RepEventRollDice && ev.RollCount > 0 && ev.RollPlayer == src.Controller
			},
			Replace: func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) error {
				for n := ev.RollCount; n > 0; n-- {
					ev.RollOneMoreAndIgnoreOne(src.Controller, src.InstanceID, "Krark's Other Thumb")
				}
				return nil
			},
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
				return src.Controller
			},
			Label:    "Krark's Other Thumb: roll two of those dice and ignore one of those results",
			RowLabel: "If you would roll a die, instead roll two of those dice and ignore one of those results.",
		}},
	})
}
