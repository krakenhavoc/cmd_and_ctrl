package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Windfall — Sorcery for {2}{U}:
//
//	"Each player discards their hand, then draws cards equal to the
//	 greatest number of cards a player discarded this way."
//
// A symmetrical refill that isn't symmetrical at all in this deck:
// every card you pitch is a discard trigger, so Windfall is a
// Marauding Mako pump, a Magmakin volley and a fistful of Treasures
// before anyone draws anything.
//
// Order matters and the engine gets it right: all the discards
// happen first (so the draw count is fixed before any card is
// drawn), and each discard emits its own event, so the payoffs
// queue while the spell is still resolving.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "08becc07-28bc-4a2f-a6b0-28a2998d2f50",
		Name:         "Windfall",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{DiscardsHand: true, EachPlayerLosesHand: true},
		// The draws wait for a prompt a discard asks (a madness offer;
		// CR 608.2c), and read the count from the step record (#4163).
		OnResolve: effects.ResolveSteps(
			effects.Instruction(func(ctx *effects.Context) error {
				most := 0
				for _, id := range effects.TablePlayers(ctx) {
					n, err := effects.DiscardWholeHand(ctx.Game, id)
					if err != nil {
						return err
					}
					most = max(most, n)
				}
				ctx.RecordStep(windfallRecord, nil, most)
				return nil
			}),
			effects.Instruction(func(ctx *effects.Context) error {
				most := ctx.StepRecord(windfallRecord).N()
				if most == 0 {
					return nil
				}
				for _, id := range effects.TablePlayers(ctx) {
					if err := (effects.DrawCards{Player: id, N: most}).Apply(ctx); err != nil {
						return err
					}
				}
				return nil
			}),
		),
	})
}

// windfallRecord is the greatest number of cards a player discarded.
const windfallRecord = "windfall/most-discarded"
