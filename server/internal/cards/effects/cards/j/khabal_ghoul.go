package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Khabál Ghoul — Creature — Zombie {2}{B}, 1/1 (Arabian Nights, S82 OLD batch 893, #5641):
//
//	"At the beginning of each end step, put a +1/+1 counter on this creature for each creature
//	 that died this turn."
//
// One trigger on every player's end step. The count is the turn's tally of creatures that died
// (tokens included), read as the trigger resolves; none put no counters, and a Ghoul that has left
// or come back as a new object (CR 400.7) gets none.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cb558dda-0c05-426d-aedc-bc07cc54db76",
		Name:         "Khabál Ghoul",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBeginEndStep, effects.AnyPlayer,
				"Khabál Ghoul — a +1/+1 counter for each creature that died this turn",
				func(g *game.Game, item *game.StackItem) error {
					n := effects.B11CreaturesDiedThisTurn(g)
					if n <= 0 || !effects.SourceIsStillThisPermanent(g, item) {
						return nil
					}
					return effects.AddCounter{Target: item.SourceCardID, Kind: game.CounterPlusOne, N: n}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
