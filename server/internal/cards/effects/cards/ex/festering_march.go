package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Festering March — Sorcery {3}{B}{B} (Future Sight, S82, #5594):
//
//	"Creatures your opponents control get -1/-1 until end of turn. Exile
//	 Festering March with three time counters on it.
//	 Suspend 3—{2}{B}"
//
// A mass shrink over the opponents' creatures, chosen as the spell resolves
// (CR 611.2c), then the shared "exile this spell with N time counters" tail,
// so the exiled card is suspended (CR 702.62b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "5a1d5b0d-335f-4ae4-94d8-60494fedb570",
		Name:           "Festering March",
		Completeness:   effects.CompletenessFull,
		Purpose:        game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepMinus, Amount: 1, OpponentsOnly: true}},
		SpecialActions: []game.SpecialAction{effects.Suspend(3, "{2}{B}")},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			if err := (effects.BoostUntilEOT{
				Match: effects.And(effects.Creature(), effects.OpponentControls()),
				Power: -1, Toughness: -1,
				Label: "Festering March — creatures your opponents control get -1/-1",
			}).Apply(ctx); err != nil {
				return err
			}
			return effects.Cmdr2S40ExileWithTimeCounters(ctx, 3)
		},
	})
}
